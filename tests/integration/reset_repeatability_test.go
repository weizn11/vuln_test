package integration_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/wayne/vuln_test/internal/app"
	"github.com/wayne/vuln_test/internal/config"
)

func TestResetRebuildsStableBaseline(t *testing.T) {
	t.Helper()

	root := t.TempDir()
	cfg := config.Default()
	cfg.DataRoot = root
	cfg.DBPath = filepath.Join(root, "app.db")
	cfg.UploadsDir = filepath.Join(root, "uploads")
	cfg.StorageDir = filepath.Join(root, "storage")
	cfg.ExportsDir = filepath.Join(root, "exports")
	cfg.TmpDir = filepath.Join(root, "tmp")

	srv, err := app.New(cfg)
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	defer srv.Close()

	if err := srv.Reset(context.Background()); err != nil {
		t.Fatalf("first reset: %v", err)
	}

	mustWriteFixture(t, filepath.Join(cfg.UploadsDir, "scratch.txt"), []byte("dirty-state"))

	if err := srv.Reset(context.Background()); err != nil {
		t.Fatalf("second reset: %v", err)
	}

	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	assertCount(t, db, "select count(*) from workspaces", 2)
	assertCount(t, db, "select count(*) from users", 5)
	assertCount(t, db, "select count(*) from memberships", 5)

	assertNotExists(t, filepath.Join(cfg.UploadsDir, "scratch.txt"))
}
