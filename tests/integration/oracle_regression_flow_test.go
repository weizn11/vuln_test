package integration_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/wayne/vuln_test/internal/app"
	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/oracle/lib"
)

func TestOracleSingleAndBatchRegressionFlow(t *testing.T) {
	cfg := config.Default()
	root := t.TempDir()
	cfg.DataRoot = root
	cfg.DBPath = root + "/app.db"
	cfg.UploadsDir = root + "/uploads"
	cfg.StorageDir = root + "/storage"
	cfg.ExportsDir = root + "/exports"
	cfg.TmpDir = root + "/tmp"
	cfg.HTTPPort = 18183
	cfg.GRPCPort = 19193

	svc, err := app.New(cfg)
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	defer svc.Close()
	if err := svc.Reset(context.Background()); err != nil {
		t.Fatalf("reset app: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runErr := make(chan error, 1)
	go func() { runErr <- svc.Run(ctx) }()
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

	target := lib.TargetConfig{
		HTTPPort:      cfg.HTTPPort,
		GRPCPort:      cfg.GRPCPort,
		InternalToken: cfg.InternalToken,
	}
	waitForServer(t, &http.Client{Timeout: 5 * time.Second}, target.BaseURL()+"/api/system/about")
	result, err := lib.RunOneWithTarget(context.Background(), "01", target)
	if err != nil {
		t.Fatalf("run one: %v", err)
	}
	if !result.Passed {
		t.Fatalf("single regression failed: %s", result.ErrText)
	}

	results, err := lib.RunAllWithTarget(context.Background(), target)
	if err != nil {
		t.Fatalf("run all: %v", err)
	}
	if len(results) != 10 {
		t.Fatalf("unexpected result count: %d", len(results))
	}
	for _, item := range results {
		if !item.Passed {
			t.Fatalf("%s failed: %s", item.ID, item.ErrText)
		}
	}
}
