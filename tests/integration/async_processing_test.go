package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/app"
	"github.com/weizn11/atlas-local-docs/internal/config"
)

func TestArchiveExportRunsThroughBackgroundWorker(t *testing.T) {
	cfg := config.Default()
	root := t.TempDir()
	cfg.DataRoot = root
	cfg.DBPath = filepath.Join(root, "app.db")
	cfg.UploadsDir = filepath.Join(root, "uploads")
	cfg.StorageDir = filepath.Join(root, "storage")
	cfg.ExportsDir = filepath.Join(root, "exports")
	cfg.TmpDir = filepath.Join(root, "tmp")
	cfg.HTTPPort = 18183
	cfg.GRPCPort = 19193

	svc, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()
	if err := svc.Reset(context.Background()); err != nil {
		t.Fatal(err)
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
		case <-time.After(3 * time.Second):
			t.Fatal("app did not stop")
		}
	}()

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, Timeout: 5 * time.Second}
	waitForServer(t, client, cfg.BaseURL()+"/api/system/about")
	login, err := client.Post(cfg.BaseURL()+"/api/session/login", "application/json", strings.NewReader(`{"email":"ethan@atlas.local","password":"Demo123!"}`))
	if err != nil {
		t.Fatal(err)
	}
	login.Body.Close()

	create, err := client.Post(cfg.BaseURL()+"/api/workspaces/atlas-research/exports", "application/json", bytes.NewBufferString(`{"document_id":"doc-atlas-1","format":"zip","profile_name":"archive-cover","output_name":"weekly-brief.zip"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer create.Body.Close()
	if create.StatusCode != http.StatusAccepted {
		t.Fatalf("create archive: %s", create.Status)
	}
	var job map[string]any
	if err := json.NewDecoder(create.Body).Decode(&job); err != nil {
		t.Fatal(err)
	}
	jobID, _ := job["id"].(string)

	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get(cfg.BaseURL() + "/api/workspaces/atlas-research/processing-jobs/" + jobID)
		if err != nil {
			t.Fatal(err)
		}
		var state map[string]any
		err = json.NewDecoder(resp.Body).Decode(&state)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if state["status"] == "completed" {
			download, err := client.Get(cfg.BaseURL() + "/api/workspaces/atlas-research/exports/" + jobID + "/download")
			if err != nil {
				t.Fatal(err)
			}
			defer download.Body.Close()
			if download.StatusCode != http.StatusOK {
				t.Fatalf("download archive: %s", download.Status)
			}
			return
		}
		if state["status"] == "failed" {
			t.Fatalf("archive failed: %v", state)
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("archive did not complete")
}
