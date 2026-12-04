package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"path/filepath"
	"testing"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/app"
	"github.com/weizn11/atlas-local-docs/internal/config"
)

func TestHTTPExportTriggersGRPCProcessing(t *testing.T) {
	cfg := config.Default()
	root := t.TempDir()
	cfg.DataRoot = root
	cfg.DBPath = filepath.Join(root, "app.db")
	cfg.UploadsDir = filepath.Join(root, "uploads")
	cfg.StorageDir = filepath.Join(root, "storage")
	cfg.ExportsDir = filepath.Join(root, "exports")
	cfg.TmpDir = filepath.Join(root, "tmp")
	cfg.HTTPPort = 18181
	cfg.GRPCPort = 19191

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

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}
	client := &http.Client{Jar: jar, Timeout: 5 * time.Second}
	waitForServer(t, client, cfg.BaseURL()+"/api/system/about")

	loginReq := bytes.NewBufferString(`{"email":"ethan@atlas.local","password":"Demo123!"}`)
	loginResp, err := client.Post(cfg.BaseURL()+"/api/session/login", "application/json", loginReq)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	loginResp.Body.Close()

	exportReq := bytes.NewBufferString(`{"document_id":"doc-atlas-1","format":"txt","profile_name":"portable","output_name":"weekly-brief.txt"}`)
	exportResp, err := client.Post(cfg.BaseURL()+"/api/workspaces/atlas-research/exports", "application/json", exportReq)
	if err != nil {
		t.Fatalf("create export: %v", err)
	}
	defer exportResp.Body.Close()
	if exportResp.StatusCode != http.StatusAccepted {
		t.Fatalf("unexpected export status: %d", exportResp.StatusCode)
	}

	var job map[string]any
	if err := json.NewDecoder(exportResp.Body).Decode(&job); err != nil {
		t.Fatalf("decode export job: %v", err)
	}
	jobID, _ := job["id"].(string)
	if jobID == "" {
		t.Fatalf("missing export job id")
	}

	downloadResp, err := client.Get(cfg.BaseURL() + "/api/workspaces/atlas-research/exports/" + jobID + "/download")
	if err != nil {
		t.Fatalf("download export: %v", err)
	}
	defer downloadResp.Body.Close()
	if downloadResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected download status: %d", downloadResp.StatusCode)
	}
}

func waitForServer(t *testing.T, client *http.Client, url string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("server not ready")
}
