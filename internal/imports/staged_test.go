package imports

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func TestStageAndFinalize(t *testing.T) {
	db, cfg := stagedTestEnvironment(t)
	archive := stagedTestArchive(t, "doc-1", "staged attachment")
	batch, err := Stage(db, cfg, "research", "member-1", "attachments.zip", archive, "attachments")
	if err != nil {
		t.Fatal(err)
	}
	if batch.Status != "staged" {
		t.Fatalf("status = %q, want staged", batch.Status)
	}
	if _, err := os.Stat(filepath.Join(cfg.UploadsDir, batch.ID, "files", "note.txt")); err != nil {
		t.Fatalf("staged entry: %v", err)
	}
	if got := stagedAttachmentCount(t, db); got != 0 {
		t.Fatalf("attachment count after stage = %d", got)
	}

	ids, err := FinalizeStaged(db, cfg, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 1 {
		t.Fatalf("attachment IDs = %v", ids)
	}
	stored, err := store.GetImportBatch(db, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != "completed" || stored.FinishedAt == "" {
		t.Fatalf("stored batch = %+v", stored)
	}
	attachment, err := store.GetAttachmentByID(db, ids[0])
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(cfg.DataRoot, attachment.StorageKey))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "staged attachment" {
		t.Fatalf("materialized content = %q", content)
	}
}

func TestFinalizeStagedVersionRejectsLinkedResource(t *testing.T) {
	db, cfg := stagedTestEnvironment(t)
	batch, err := Stage(db, cfg, "research", "member-1", "attachments.zip", stagedTestArchive(t, "doc-1", "staged attachment"), "attachments")
	if err != nil {
		t.Fatal(err)
	}
	sharedPath := filepath.Join(cfg.SharedLibraryDir, "shared.txt")
	if err := os.WriteFile(sharedPath, []byte("shared attachment"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := LinkStagedResource(db, cfg, batch.ID, "files/note.txt", sharedPath); err != nil {
		t.Fatal(err)
	}
	stagedPath := filepath.Join(cfg.UploadsDir, batch.ID, "files", "note.txt")
	info, err := os.Lstat(stagedPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("staged entry is not a symbolic link")
	}
	if ids, err := FinalizeStagedVersion(db, cfg, batch.ID); err == nil {
		t.Fatalf("expected linked entry to be rejected, IDs = %v", ids)
	}
	stored, err := store.GetImportBatch(db, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != "staged" {
		t.Fatalf("status = %q, want staged", stored.Status)
	}
	if got := stagedAttachmentCount(t, db); got != 0 {
		t.Fatalf("attachment count = %d", got)
	}
}

func stagedTestEnvironment(t *testing.T) (*sql.DB, config.Config) {
	t.Helper()
	root := t.TempDir()
	cfg := config.Config{
		DataRoot:         root,
		DBPath:           filepath.Join(root, "app.db"),
		UploadsDir:       filepath.Join(root, "uploads"),
		SharedLibraryDir: filepath.Join(root, "library"),
		StorageDir:       filepath.Join(root, "storage"),
		ExportsDir:       filepath.Join(root, "exports"),
		TmpDir:           filepath.Join(root, "tmp"),
	}
	if err := runtime.EnsureRuntimePaths(cfg); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if err := store.Migrate(db); err != nil {
		db.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`insert into workspaces (id, slug, name, status, created_at) values (?, ?, ?, ?, ?)`,
		"ws-1", "research", "Research", "active", "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateDocument(db, domain.Document{
		ID: "doc-1", WorkspaceID: "ws-1", Slug: "notes", Title: "Notes",
	}); err != nil {
		t.Fatal(err)
	}
	return db, cfg
}

func stagedTestArchive(t *testing.T, documentID, content string) []byte {
	t.Helper()
	manifest, err := json.Marshal(AttachmentManifest{Attachments: []AttachmentImport{{
		Entry: "files/note.txt", DocumentID: documentID, OutputName: "note.txt",
	}}})
	if err != nil {
		t.Fatal(err)
	}
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, data := range map[string][]byte{
		"manifest.json":  manifest,
		"files/note.txt": []byte(content),
	} {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func stagedAttachmentCount(t *testing.T, db *sql.DB) int {
	t.Helper()
	var count int
	if err := db.QueryRow(`select count(*) from attachments`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}
