package contract_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/app"
	"github.com/weizn11/atlas-local-docs/internal/config"
)

func TestPublicBusinessFlowContract(t *testing.T) {
	cfg := newTestConfig(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	service, err := app.New(cfg)
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	defer service.Close()

	if err := service.Reset(context.Background()); err != nil {
		t.Fatalf("reset app: %v", err)
	}

	runErr := make(chan error, 1)
	go func() { runErr <- service.Run(ctx) }()
	defer func() {
		cancel()
		select {
		case err := <-runErr:
			if err != nil {
				t.Fatalf("run app: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("app did not stop")
		}
	}()

	client := newTestClient(t)
	waitForHTTPReady(t, client, cfg)

	resp := mustRequest(t, client, http.MethodPost, cfg.BaseURL()+"/api/session/login", "application/json", `{"email":"ethan@atlas.local","password":"Demo123!"}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected login status: %d", resp.StatusCode)
	}

	var sessionView map[string]any
	mustDecodeJSON(t, resp, &sessionView)

	sessionResp := mustRequest(t, client, http.MethodGet, cfg.BaseURL()+"/api/session", "", "")
	defer sessionResp.Body.Close()
	if sessionResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected session status: %d", sessionResp.StatusCode)
	}

	docsResp := mustRequest(t, client, http.MethodGet, cfg.BaseURL()+"/api/workspaces/atlas-research/documents", "", "")
	defer docsResp.Body.Close()
	if docsResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected document status: %d", docsResp.StatusCode)
	}
}

func newTestConfig(t *testing.T) config.Config {
	t.Helper()
	root := t.TempDir()
	cfg := config.Default()
	cfg.DataRoot = root
	cfg.DBPath = filepath.Join(root, "app.db")
	cfg.UploadsDir = filepath.Join(root, "uploads")
	cfg.StorageDir = filepath.Join(root, "storage")
	cfg.ExportsDir = filepath.Join(root, "exports")
	cfg.TmpDir = filepath.Join(root, "tmp")
	cfg.HTTPPort = 18180
	cfg.GRPCPort = 19190
	return cfg
}

func newTestClient(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}
	return &http.Client{Jar: jar, Timeout: 5 * time.Second}
}

func waitForHTTPReady(t *testing.T, client *http.Client, cfg config.Config) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get(cfg.BaseURL() + "/api/system/about")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("http service did not become ready")
}

func mustRequest(t *testing.T, client *http.Client, method, url, contentType, body string) *http.Response {
	t.Helper()
	var reqBody *os.File
	_ = reqBody
	req, err := http.NewRequest(method, url, http.NoBody)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != "" {
		req, err = http.NewRequest(method, url, stringReader(body))
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	return resp
}

func mustDecodeJSON(t *testing.T, resp *http.Response, target any) {
	t.Helper()
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		t.Fatalf("decode json: %v", err)
	}
}
