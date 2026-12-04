package jobs

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	appRuntime "github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

type processorFixture struct {
	cfg config.Config
	db  *sql.DB
}

func newProcessorFixture(t *testing.T) processorFixture {
	t.Helper()
	root := t.TempDir()
	cfg := config.Config{
		DataRoot:   root,
		DBPath:     filepath.Join(root, "app.db"),
		UploadsDir: filepath.Join(root, "uploads"),
		StorageDir: filepath.Join(root, "storage"),
		ExportsDir: filepath.Join(root, "exports"),
		TmpDir:     filepath.Join(root, "tmp"),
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
	if _, err := db.Exec(`insert into workspaces (id, slug, name, status, created_at) values ('ws-test', 'test-workspace', 'Test Workspace', 'active', ?)`, storeNow()); err != nil {
		t.Fatal(err)
	}
	return processorFixture{cfg: cfg, db: db}
}

func (f processorFixture) addDocument(t *testing.T, id, slug, title, body string) domain.Document {
	t.Helper()
	item := domain.Document{
		ID: id, WorkspaceID: "ws-test", WorkspaceSlug: "test-workspace", Slug: slug,
		Title: title, BodySource: body, TemplateID: "tpl-test", OwnerMembershipID: "m-test",
		Visibility: "workspace", Status: "published", CreatedAt: storeNow(), UpdatedAt: storeNow(),
	}
	if err := store.CreateDocument(f.db, item); err != nil {
		t.Fatal(err)
	}
	return item
}

func (f processorFixture) addExportJob(t *testing.T, job domain.ProcessingJob, documentID string) {
	t.Helper()
	payload := job.Payload
	format, _ := payload["format"].(string)
	profileName, _ := payload["profile_name"].(string)
	outputName, _ := payload["output_name"].(string)
	sourceJobID, _ := payload["source_job_id"].(string)
	shareGrantID, _ := payload["share_grant_id"].(string)
	if err := store.CreateExportJob(f.db, domain.ExportJob{
		ID: job.ID, WorkspaceID: job.WorkspaceID, DocumentID: documentID, RequestedBy: job.RequestedBy,
		Format: format, ProfileName: profileName, OutputName: outputName, SourceJobID: sourceJobID,
		ShareGrantID: shareGrantID, Parameters: map[string]any{"output_name": outputName}, Status: "queued",
		CreatedAt: storeNow(), UpdatedAt: storeNow(),
	}); err != nil {
		t.Fatal(err)
	}
}

func (f processorFixture) runJob(t *testing.T, job domain.ProcessingJob, documentID string, withExport bool) domain.ProcessingJob {
	t.Helper()
	if withExport {
		f.addExportJob(t, job, documentID)
	}
	if err := store.CreateProcessingJob(f.db, job); err != nil {
		t.Fatal(err)
	}
	processor := NewProcessor(f.cfg, f.db)
	if err := processor.DispatchJob(context.Background(), job.ID, "test-workspace"); err != nil {
		t.Fatal(err)
	}
	stored, err := store.GetProcessingJob(f.db, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != "queued" {
		t.Fatalf("dispatch changed job status to %q", stored.Status)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		processor.Run(ctx)
		close(done)
	}()
	completed := f.waitForJob(t, job.ID)
	cancel()
	<-done
	return completed
}

func (f processorFixture) waitForJob(t *testing.T, jobID string) domain.ProcessingJob {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		job, err := store.GetProcessingJob(f.db, jobID)
		if err != nil {
			t.Fatal(err)
		}
		if job.Status == "completed" || job.Status == "failed" {
			return job
		}
		if time.Now().After(deadline) {
			t.Fatalf("job %s remained %s", jobID, job.Status)
		}
		<-ticker.C
	}
}

func (f processorFixture) artifactContent(t *testing.T, jobID string) (domain.Artifact, []byte) {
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

func testPayload(t *testing.T, payload any) map[string]any {
	t.Helper()
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func queuedJob(id, kind string, payload any) domain.ProcessingJob {
	return domain.ProcessingJob{
		ID: id, WorkspaceID: "ws-test", RequestedBy: "m-test", Kind: kind,
		Payload: payload.(map[string]any), Status: "queued", CreatedAt: storeNow(), UpdatedAt: storeNow(),
	}
}
