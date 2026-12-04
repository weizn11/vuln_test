package integrations

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	appRuntime "github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func TestScheduledProbeRecordsRegisteredResponse(t *testing.T) {
	var requestID atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID.Store(r.Header.Get("X-Request-ID"))
		_, _ = w.Write([]byte("integration healthy"))
	}))
	defer server.Close()
	fixture := newIntegrationFixture(t)
	integration := domain.IntegrationEndpoint{
		ID: "integration-1", WorkspaceID: "ws-test", Kind: "fetcher", DisplayName: "Partner callback",
		TargetURL: server.URL + "/health", AllowOrigin: server.URL, ProbeMode: "summary", Status: "active",
		CreatedAt: time.Now().UTC().Format(time.RFC3339), UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := store.CreateIntegration(fixture.db, integration); err != nil {
		t.Fatal(err)
	}
	probe, err := RunScheduledProbe(context.Background(), fixture.db, fixture.cfg, "ws-test", "job-probe", "m-test", integration.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if probe.Status != "completed" || probe.ResponseStatus != http.StatusOK || probe.JobID != "job-probe" {
		t.Fatalf("unexpected probe: %+v", probe)
	}
	if probe.ResultSummary != "integration healthy" || requestID.Load() != "job-probe" {
		t.Fatalf("unexpected response or request id: %q %v", probe.ResultSummary, requestID.Load())
	}
	stored, err := store.GetProbeRun(fixture.db, probe.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.EvidenceKey == "" || stored.StartedAt == "" || stored.FinishedAt == "" {
		t.Fatalf("incomplete stored probe: %+v", stored)
	}
	content, err := os.ReadFile(filepath.Join(fixture.cfg.DataRoot, stored.EvidenceKey))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != probe.ResultSummary {
		t.Fatalf("got diagnostic content %q", content)
	}
}

func TestScheduledProbeFollowsRegisteredRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/moved" {
			http.Redirect(w, r, "/health", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte("redirect complete"))
	}))
	defer server.Close()
	fixture := newIntegrationFixture(t)
	integration := domain.IntegrationEndpoint{
		ID: "integration-1", WorkspaceID: "ws-test", Kind: "fetcher", DisplayName: "Moved callback",
		TargetURL: server.URL + "/moved", AllowOrigin: server.URL, ProbeMode: "summary", Status: "active",
	}
	if err := store.CreateIntegration(fixture.db, integration); err != nil {
		t.Fatal(err)
	}
	probe, err := RunScheduledProbe(context.Background(), fixture.db, fixture.cfg, "ws-test", "job-probe", "m-test", integration.ID, "summary")
	if err != nil {
		t.Fatal(err)
	}
	if probe.ResultSummary != "redirect complete" {
		t.Fatalf("got response %q", probe.ResultSummary)
	}
}

func TestValidateTargetUsesConfiguredOrigin(t *testing.T) {
	allowed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer allowed.Close()
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer other.Close()
	if err := ValidateTarget(allowed.URL+"/health", allowed.URL); err != nil {
		t.Fatal(err)
	}
	if err := ValidateTarget(other.URL+"/health", allowed.URL); err == nil {
		t.Fatal("expected a different origin to be rejected")
	}
}

func TestFetchLimitsResponseSize(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", int(maxResponseBytes)+1)))
	}))
	defer server.Close()
	_, err := FetchURL(server.URL)
	if err == nil || !strings.Contains(err.Error(), "response exceeds") {
		t.Fatalf("expected response size error, got %v", err)
	}
}

type integrationFixture struct {
	cfg config.Config
	db  *sql.DB
}

func newIntegrationFixture(t *testing.T) integrationFixture {
	t.Helper()
	root := t.TempDir()
	cfg := config.Config{
		DataRoot: root, DBPath: filepath.Join(root, "app.db"), UploadsDir: filepath.Join(root, "uploads"),
		StorageDir: filepath.Join(root, "storage"), ExportsDir: filepath.Join(root, "exports"), TmpDir: filepath.Join(root, "tmp"),
	}
	if err := appRuntime.EnsureRuntimePaths(cfg); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`insert into workspaces (id, slug, name, status, created_at) values ('ws-test', 'test-workspace', 'Test Workspace', 'active', ?)`, time.Now().UTC().Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	return integrationFixture{cfg: cfg, db: db}
}
