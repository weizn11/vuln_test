package batch

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

const testTime = "2026-01-01T00:00:00Z"

type serviceFixture struct {
	cfg     config.Config
	db      *sql.DB
	service *Service
}

func newServiceFixture(t *testing.T) serviceFixture {
	t.Helper()
	root := t.TempDir()
	cfg := config.Config{DataRoot: root, DBPath: filepath.Join(root, "app.db")}
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	for _, workspace := range []struct {
		id   string
		slug string
		name string
	}{
		{id: "ws-atlas", slug: "atlas-research", name: "Atlas Research"},
		{id: "ws-northstar", slug: "northstar-studio", name: "Northstar Studio"},
	} {
		if _, err := db.Exec(`insert into workspaces (id, slug, name, status, created_at) values (?, ?, ?, 'active', ?)`, workspace.id, workspace.slug, workspace.name, testTime); err != nil {
			t.Fatal(err)
		}
	}
	addProcessingJob(t, db, "job-atlas-shared", "ws-atlas", "completed")
	storageKey := filepath.Join("exports", "job-atlas-shared.txt")
	writeArtifactFile(t, cfg, storageKey, "Weekly Brief\nAtlas weekly intelligence summary\n")
	if err := store.CreateArtifact(db, domain.Artifact{
		ID: "artifact-atlas-shared", JobID: "job-atlas-shared", WorkspaceID: "ws-atlas",
		Name: "weekly-brief.txt", Kind: "export", StorageKey: storageKey,
		ContentType: "text/plain; charset=utf-8", CreatedAt: testTime,
	}); err != nil {
		t.Fatal(err)
	}
	return serviceFixture{cfg: cfg, db: db, service: NewService(db)}
}

func TestPreviewReturnsAtlasTextArtifact(t *testing.T) {
	fixture := newServiceFixture(t)
	items, err := fixture.service.Preview(context.Background(), fixture.cfg, "atlas-research", []Item{{
		SourceWorkspaceSlug: "atlas-research",
		SourceJobID:         "job-atlas-shared",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	if items[0].SourceWorkspaceSlug != "atlas-research" || items[0].SourceJobID != "job-atlas-shared" {
		t.Fatalf("unexpected source identifiers: %+v", items[0])
	}
	if items[0].Content != "Weekly Brief\nAtlas weekly intelligence summary\n" {
		t.Fatalf("unexpected content: %q", items[0].Content)
	}
}

func TestReviewedPreviewRequiresSourceMetadata(t *testing.T) {
	fixture := newServiceFixture(t)
	addProcessingJob(t, fixture.db, "job-northstar-review", "ws-northstar", "completed")
	_, err := fixture.service.ReviewedPreview(context.Background(), fixture.cfg, "atlas-research", []Item{{
		SourceWorkspaceSlug: "atlas-research",
		SourceJobID:         "job-northstar-review",
	}})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("got error %v, want ErrNotFound", err)
	}
}

func TestPreviewItemCountBounds(t *testing.T) {
	fixture := newServiceFixture(t)
	items := make([]Item, MaxItems)
	for i := range items {
		items[i] = Item{SourceWorkspaceSlug: "atlas-research", SourceJobID: "job-atlas-shared"}
	}
	previewed, err := fixture.service.Preview(context.Background(), fixture.cfg, "atlas-research", items)
	if err != nil || len(previewed) != MaxItems {
		t.Fatalf("maximum item count: len=%d err=%v", len(previewed), err)
	}
	for _, invalid := range [][]Item{nil, make([]Item, MaxItems+1)} {
		if _, err := fixture.service.Preview(context.Background(), fixture.cfg, "atlas-research", invalid); !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("item count %d: got error %v, want ErrInvalidRequest", len(invalid), err)
		}
	}
}

func TestPreviewRequiresMatchingOuterWorkspace(t *testing.T) {
	fixture := newServiceFixture(t)
	for _, preview := range []func(context.Context, config.Config, string, []Item) ([]Item, error){
		fixture.service.Preview,
		fixture.service.ReviewedPreview,
	} {
		_, err := preview(context.Background(), fixture.cfg, "atlas-research", []Item{{
			SourceWorkspaceSlug: "northstar-studio",
			SourceJobID:         "job-atlas-shared",
		}})
		if !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("got error %v, want ErrInvalidRequest", err)
		}
	}
}

func TestPreviewUsesExportArtifactFallback(t *testing.T) {
	fixture := newServiceFixture(t)
	addProcessingJob(t, fixture.db, "job-atlas-legacy", "ws-atlas", "completed")
	storageKey := filepath.Join("exports", "job-atlas-legacy.txt")
	writeArtifactFile(t, fixture.cfg, storageKey, "Legacy Atlas brief\n")
	if err := store.CreateExportArtifact(fixture.db, domain.ExportArtifact{
		ID: "export-artifact-atlas-legacy", JobID: "job-atlas-legacy", WorkspaceID: "ws-atlas",
		StorageKey: storageKey, ContentType: "text/plain; charset=utf-8", CreatedAt: testTime,
	}); err != nil {
		t.Fatal(err)
	}
	items, err := fixture.service.Preview(context.Background(), fixture.cfg, "atlas-research", []Item{{
		SourceWorkspaceSlug: "atlas-research", SourceJobID: "job-atlas-legacy",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Content != "Legacy Atlas brief\n" {
		t.Fatalf("unexpected fallback result: %+v", items)
	}
}

func addProcessingJob(t *testing.T, db *sql.DB, id, workspaceID, status string) {
	t.Helper()
	if err := store.CreateProcessingJob(db, domain.ProcessingJob{
		ID: id, WorkspaceID: workspaceID, Kind: domain.JobKindExportRender,
		Status: status, CreatedAt: testTime, UpdatedAt: testTime,
	}); err != nil {
		t.Fatal(err)
	}
}

func writeArtifactFile(t *testing.T, cfg config.Config, storageKey, content string) {
	t.Helper()
	target := filepath.Join(cfg.DataRoot, storageKey)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
