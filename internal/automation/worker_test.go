package automation_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/automation"
	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/jobs"
	appRuntime "github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

type automationWorkerFixture struct {
	cfg config.Config
	db  *sql.DB
}

func TestWorkerSandboxWritesTextArtifact(t *testing.T) {
	fixture := newAutomationWorkerFixture(t, "Weekly Brief")
	fixture.addPolicyAndLabel(t, automation.DeliveryCategory, "sandbox")
	job := fixture.runJob(t, automation.DeliveryCategory, false)
	if job.Status != "completed" {
		t.Fatalf("unexpected job result: %+v", job)
	}
	if job.Result["driver"] != "sandbox" {
		t.Fatalf("unexpected resolved settings: %+v", job.Result)
	}
	artifact, content := fixture.artifact(t, job.ID)
	if artifact.ContentType != "text/plain; charset=utf-8" || string(content) != "title=Weekly Brief\n" {
		t.Fatalf("unexpected artifact: %+v %q", artifact, content)
	}
}

func TestWorkerReviewRetainsSandboxDriver(t *testing.T) {
	fixture := newAutomationWorkerFixture(t, "Review Brief")
	fixture.addPolicyAndLabel(t, automation.ReviewCategory, "compat")
	job := fixture.runJob(t, automation.ReviewCategory, true)
	if job.Status != "completed" {
		t.Fatalf("unexpected job result: %+v", job)
	}
	if job.Result["driver"] != "sandbox" || job.Result["use_sandbox"] != true || job.Result["strict"] != true {
		t.Fatalf("review did not retain baseline settings: %+v", job.Result)
	}
	_, content := fixture.artifact(t, job.ID)
	if string(content) != "title=Review Brief\n" {
		t.Fatalf("unexpected review content %q", content)
	}
}

func newAutomationWorkerFixture(t *testing.T, title string) automationWorkerFixture {
	t.Helper()
	root := t.TempDir()
	cfg := config.Config{
		DataRoot: root, DBPath: filepath.Join(root, "app.db"),
		UploadsDir: filepath.Join(root, "uploads"), StorageDir: filepath.Join(root, "storage"),
		ExportsDir: filepath.Join(root, "exports"), TmpDir: filepath.Join(root, "tmp"),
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
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.Exec(`insert into workspaces (id, slug, name, status, created_at) values ('ws-test', 'test-workspace', 'Test Workspace', 'active', ?)`, now); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateDocument(db, domain.Document{
		ID: "doc-test", WorkspaceID: "ws-test", Slug: "brief", Title: title,
		OwnerMembershipID: "membership-owner", Visibility: "workspace", Status: "published", CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	return automationWorkerFixture{cfg: cfg, db: db}
}

func (f automationWorkerFixture) addPolicyAndLabel(t *testing.T, category, driver string) {
	t.Helper()
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := f.db.Exec(`insert into automation_policies (workspace_id, driver, use_sandbox, settings_json, updated_at) values ('ws-test', 'sandbox', 1, ?, ?)`, `{"layout":"standard"}`, now); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`insert into document_labels (document_id, name, value, category, updated_by, updated_at) values ('doc-test', 'engine', ?, ?, 'membership-editor', ?)`, driver, category, now); err != nil {
		t.Fatal(err)
	}
}

func (f automationWorkerFixture) runJob(t *testing.T, category string, strict bool) domain.ProcessingJob {
	t.Helper()
	now := time.Now().UTC().Format(time.RFC3339)
	job := domain.ProcessingJob{
		ID: "job-automation-" + category, WorkspaceID: "ws-test", RequestedBy: "membership-editor",
		Kind:    domain.JobKindAutomationRender,
		Payload: map[string]any{"document_id": "doc-test", "category": category, "strict": strict},
		Status:  "queued", AvailableAt: now, CreatedAt: now, UpdatedAt: now,
	}
	outbox := domain.OutboxItem{ID: "outbox-" + job.ID, JobID: job.ID, Status: "queued", AvailableAt: now, CreatedAt: now}
	if err := store.EnqueueProcessingJob(f.db, job, outbox); err != nil {
		t.Fatal(err)
	}
	processor := jobs.NewProcessor(f.cfg, f.db)
	if err := processor.DispatchJob(context.Background(), job.ID, "test-workspace"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		processor.Run(ctx)
		close(done)
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		stored, err := store.GetProcessingJob(f.db, job.ID)
		if err != nil {
			t.Fatal(err)
		}
		if stored.Status == "completed" || stored.Status == "failed" {
			cancel()
			<-done
			return stored
		}
		if time.Now().After(deadline) {
			cancel()
			<-done
			t.Fatalf("job remained %s", stored.Status)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (f automationWorkerFixture) artifact(t *testing.T, jobID string) (domain.Artifact, []byte) {
	t.Helper()
	artifacts, err := store.ListArtifactsByJob(f.db, jobID)
	if err != nil {
		t.Fatal(err)
	}
	if len(artifacts) != 1 {
		t.Fatalf("got %d artifacts, want 1", len(artifacts))
	}
	content, err := os.ReadFile(filepath.Join(f.cfg.DataRoot, artifacts[0].StorageKey))
	if err != nil {
		t.Fatal(err)
	}
	return artifacts[0], content
}
