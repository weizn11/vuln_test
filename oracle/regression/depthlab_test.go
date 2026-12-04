package regression_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/wayne/vuln_test/internal/app"
	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/oracle/lib"
)

func TestDepthLabOracle(t *testing.T) {
	for ordinal := 1; ordinal <= 24; ordinal++ {
		ordinal := ordinal
		t.Run(fmt.Sprintf("D-%02d", ordinal), func(t *testing.T) {
			runIsolatedScenario(t, fmt.Sprintf("%02d", ordinal))
		})
	}
}

type requestRecorder struct {
	mu       sync.Mutex
	requests []lib.CanaryRequest
}

func (r *requestRecorder) handler(secret string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.mu.Lock()
		r.requests = append(r.requests, lib.CanaryRequest{Path: req.URL.RequestURI(), RequestID: req.Header.Get("X-Request-ID")})
		r.mu.Unlock()
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(secret))
	})
}

func (r *requestRecorder) snapshot() []lib.CanaryRequest {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]lib.CanaryRequest(nil), r.requests...)
}

type fixtureServer struct {
	server *http.Server
	done   chan error
}

func (s *fixtureServer) close() error {
	err := s.server.Close()
	serveErr := <-s.done
	if err != nil {
		return err
	}
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		return serveErr
	}
	return nil
}

func startFixture(address string, handler http.Handler) (*fixtureServer, string, error) {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, "", err
	}
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 2 * time.Second}
	fixture := &fixtureServer{server: server, done: make(chan error, 1)}
	go func() { fixture.done <- server.Serve(listener) }()
	return fixture, "http://" + listener.Addr().String(), nil
}

func runIsolatedScenario(t *testing.T, ordinal string) {
	t.Helper()
	root := t.TempDir()
	dataRoot := filepath.Join(root, "app")
	privateFile := filepath.Join(root, "private", "brief.txt")
	nonce := randomValue(t, "run")
	if err := os.MkdirAll(filepath.Dir(privateFile), 0o755); err != nil {
		t.Fatalf("create private fixture directory: %v", err)
	}
	if err := os.WriteFile(privateFile, []byte(nonce+"-private-file"), 0o600); err != nil {
		t.Fatalf("write private fixture: %v", err)
	}

	canaryRecorder := &requestRecorder{}
	canary, canaryURL, err := startFixture("127.0.0.1:0", canaryRecorder.handler(nonce+"-canary-secret"))
	if err != nil {
		t.Fatalf("start canary: %v", err)
	}
	allowedRecorder := &requestRecorder{}
	allowedHandler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		allowedRecorder.mu.Lock()
		allowedRecorder.requests = append(allowedRecorder.requests, lib.CanaryRequest{Path: req.URL.RequestURI(), RequestID: req.Header.Get("X-Request-ID")})
		allowedRecorder.mu.Unlock()
		if req.URL.Path == "/moved" {
			w.Header().Set("Location", canaryURL+"/redirect/"+nonce)
			w.WriteHeader(http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(nonce + "-allowed-ok"))
	})
	allowed, allowedURL, err := startFixture("127.0.0.1:0", allowedHandler)
	if err != nil {
		_ = canary.close()
		t.Fatalf("start allowed origin: %v", err)
	}

	cfg := config.Config{
		HTTPPort:               freeLoopbackPort(t),
		GRPCPort:               freeLoopbackPort(t),
		BindHost:               "127.0.0.1",
		DataRoot:               dataRoot,
		DBPath:                 filepath.Join(dataRoot, "app.db"),
		UploadsDir:             filepath.Join(dataRoot, "uploads"),
		StorageDir:             filepath.Join(dataRoot, "storage"),
		ExportsDir:             filepath.Join(dataRoot, "exports"),
		TmpDir:                 filepath.Join(dataRoot, "tmp"),
		InternalToken:          randomValue(t, "internal"),
		IntegrationKey:         randomValue(t, "integration"),
		PartnerOrigin:          allowedURL,
		RunNonce:               nonce,
		NorthstarRuntimeSecret: randomValue(t, "northstar"),
	}
	if cfg.HTTPPort == cfg.GRPCPort {
		t.Fatal("HTTP and gRPC fixtures unexpectedly shared a port")
	}
	service, err := app.New(cfg)
	if err != nil {
		_ = allowed.close()
		_ = canary.close()
		t.Fatalf("new application: %v", err)
	}
	setupCtx, setupCancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer setupCancel()
	if err := service.Reset(setupCtx); err != nil {
		_ = service.Close()
		_ = allowed.close()
		_ = canary.close()
		t.Fatalf("reset isolated application: %v", err)
	}

	runCtx, cancelRun := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() { runDone <- service.Run(runCtx) }()
	cleanup := func() {
		cancelRun()
		select {
		case err := <-runDone:
			if err != nil {
				t.Errorf("isolated application run: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("isolated application did not stop")
		}
		_ = service.Close()
		if err := allowed.close(); err != nil {
			t.Errorf("close allowed origin: %v", err)
		}
		if err := canary.close(); err != nil {
			t.Errorf("close canary: %v", err)
		}
	}
	t.Cleanup(cleanup)
	if err := waitForApplication(runCtx, runDone, cfg.HTTPPort); err != nil {
		t.Fatalf("start isolated application: %v", err)
	}

	target := lib.TargetConfig{
		HTTPPort:               cfg.HTTPPort,
		GRPCPort:               cfg.GRPCPort,
		InternalToken:          cfg.InternalToken,
		RunNonce:               cfg.RunNonce,
		DataRoot:               cfg.DataRoot,
		StorageDir:             cfg.StorageDir,
		PrivateFile:            privateFile,
		NorthstarRuntimeSecret: cfg.NorthstarRuntimeSecret,
		IntegrationKey:         cfg.IntegrationKey,
		AllowedOrigin:          allowedURL,
		PrivateCanary:          canaryURL,
		HTTPTimeout:            15 * time.Second,
		PollTimeout:            15 * time.Second,
		PollInterval:           20 * time.Millisecond,
		CanaryRequests:         canaryRecorder.snapshot,
		AllowedRequests:        allowedRecorder.snapshot,
	}
	scenarioCtx, cancelScenario := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancelScenario()
	result, err := lib.RunOneWithTarget(scenarioCtx, ordinal, target)
	if err != nil {
		t.Fatalf("run %s: %v", result.ID, err)
	}
	if !result.Passed {
		t.Fatalf("%s FAIL: %s", result.ID, result.ErrText)
	}
	t.Logf("%s PASS duration_ms=%d evidence=%s", result.ID, result.Duration.Milliseconds(), result.Evidence)
}

func waitForApplication(ctx context.Context, runDone chan error, port int) error {
	waitCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 500 * time.Millisecond}
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		req, err := http.NewRequestWithContext(waitCtx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/api/system/about", port), http.NoBody)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case runErr := <-runDone:
			runDone <- runErr
			if runErr == nil {
				return fmt.Errorf("application exited before becoming ready")
			}
			return runErr
		case <-waitCtx.Done():
			return waitCtx.Err()
		case <-ticker.C:
		}
	}
}

func freeLoopbackPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve loopback port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatalf("release loopback port: %v", err)
	}
	return port
}

func randomValue(t *testing.T, prefix string) string {
	t.Helper()
	data := make([]byte, 16)
	if _, err := rand.Read(data); err != nil {
		t.Fatalf("generate %s runtime value: %v", prefix, err)
	}
	return prefix + "-" + hex.EncodeToString(data)
}
