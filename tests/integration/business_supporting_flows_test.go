package integration_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/app"
	"github.com/weizn11/atlas-local-docs/internal/config"
)

func TestSupportingBusinessFlows(t *testing.T) {
	cfg := config.Default()
	root := t.TempDir()
	cfg.DataRoot = root
	cfg.DBPath = filepath.Join(root, "app.db")
	cfg.UploadsDir = filepath.Join(root, "uploads")
	cfg.StorageDir = filepath.Join(root, "storage")
	cfg.ExportsDir = filepath.Join(root, "exports")
	cfg.TmpDir = filepath.Join(root, "tmp")
	cfg.HTTPPort = 18182
	cfg.GRPCPort = 19192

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

	loginResp, err := client.Post(cfg.BaseURL()+"/api/session/login", "application/json", strings.NewReader(`{"email":"ethan@atlas.local","password":"Demo123!"}`))
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected login status: %d", loginResp.StatusCode)
	}

	t.Run("attachment upload and download", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		if err := writer.WriteField("document_id", "doc-atlas-1"); err != nil {
			t.Fatalf("write document id: %v", err)
		}
		part, err := writer.CreateFormFile("file", "brief.txt")
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := part.Write([]byte("weekly brief attachment")); err != nil {
			t.Fatalf("write file body: %v", err)
		}
		if err := writer.Close(); err != nil {
			t.Fatalf("close writer: %v", err)
		}

		resp, err := client.Post(cfg.BaseURL()+"/api/workspaces/atlas-research/attachments", writer.FormDataContentType(), body)
		if err != nil {
			t.Fatalf("upload attachment: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("unexpected attachment status: %d", resp.StatusCode)
		}
		var attachment map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&attachment); err != nil {
			t.Fatalf("decode attachment: %v", err)
		}
		attachmentID, _ := attachment["id"].(string)
		downloadResp, err := client.Get(cfg.BaseURL() + "/api/workspaces/atlas-research/attachments/" + attachmentID + "/download")
		if err != nil {
			t.Fatalf("download attachment: %v", err)
		}
		defer downloadResp.Body.Close()
		if downloadResp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected attachment download status: %d", downloadResp.StatusCode)
		}
	})

	t.Run("template preview", func(t *testing.T) {
		resp, err := client.Post(cfg.BaseURL()+"/api/workspaces/atlas-research/templates/tpl-atlas-1/preview", "application/json", strings.NewReader(`{"document_id":"doc-atlas-1","preview_inputs":{"section":"summary"}}`))
		if err != nil {
			t.Fatalf("preview template: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected preview status: %d", resp.StatusCode)
		}
		var view map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&view); err != nil {
			t.Fatalf("decode preview: %v", err)
		}
		rendered, _ := view["rendered"].(string)
		if !strings.Contains(rendered, "Atlas weekly intelligence summary") {
			t.Fatalf("preview missing document body: %q", rendered)
		}
	})

	t.Run("import package submit and status", func(t *testing.T) {
		archive := buildZipArchive(t, map[string]string{
			"imports/brief.txt": "uploaded from import batch",
		})
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		if err := writer.WriteField("import_kind", "attachments"); err != nil {
			t.Fatalf("write import kind: %v", err)
		}
		part, err := writer.CreateFormFile("archive", "attachments.zip")
		if err != nil {
			t.Fatalf("create archive part: %v", err)
		}
		if _, err := part.Write(archive); err != nil {
			t.Fatalf("write archive: %v", err)
		}
		if err := writer.Close(); err != nil {
			t.Fatalf("close writer: %v", err)
		}

		resp, err := client.Post(cfg.BaseURL()+"/api/workspaces/atlas-research/imports", writer.FormDataContentType(), body)
		if err != nil {
			t.Fatalf("submit import: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusAccepted {
			t.Fatalf("unexpected import status: %d", resp.StatusCode)
		}
		var batch map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
			t.Fatalf("decode batch: %v", err)
		}
		batchID, _ := batch["id"].(string)
		statusResp, err := client.Get(cfg.BaseURL() + "/api/workspaces/atlas-research/imports/" + batchID)
		if err != nil {
			t.Fatalf("get batch status: %v", err)
		}
		defer statusResp.Body.Close()
		if statusResp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected import status response: %d", statusResp.StatusCode)
		}
	})

	t.Run("anonymous integration probe", func(t *testing.T) {
		resp, err := client.Post(cfg.BaseURL()+"/api/workspaces/atlas-research/integrations/probe", "application/json", strings.NewReader(`{"target_url":"http://127.0.0.1:18182/api/system/about","probe_mode":"fetch"}`))
		if err != nil {
			t.Fatalf("probe integration: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected probe status: %d", resp.StatusCode)
		}
		var probe map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&probe); err != nil {
			t.Fatalf("decode probe: %v", err)
		}
		if probe["id"] == "" {
			t.Fatalf("missing probe id")
		}
	})

	t.Run("membership patch", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodPatch, cfg.BaseURL()+"/api/workspaces/atlas-research/members/m-user-ethan", strings.NewReader(`{"display_name":"Atlas Operator","profile":{"display_name":"Atlas Operator"}}`))
		if err != nil {
			t.Fatalf("new patch request: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("patch member: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected patch status: %d", resp.StatusCode)
		}
		var membership map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&membership); err != nil {
			t.Fatalf("decode membership: %v", err)
		}
		title, _ := membership["title"].(string)
		if title != "Atlas Operator" {
			t.Fatalf("expected updated display name, got %q", title)
		}
	})
}

func buildZipArchive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	buf := &bytes.Buffer{}
	zw := zip.NewWriter(buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("zip write %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}
