package integration_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/weizn11/atlas-local-docs/internal/app"
	"github.com/weizn11/atlas-local-docs/internal/config"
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

	assertAtLeast(t, db, "select count(*) from workspaces", 3)
	assertAtLeast(t, db, "select count(*) from users", 7)
	assertAtLeast(t, db, "select count(*) from memberships", 7)

	assertNotExists(t, filepath.Join(cfg.UploadsDir, "scratch.txt"))
}

func TestResetSeedsIntegrationTargetsForConfiguredHTTPPort(t *testing.T) {
	root := t.TempDir()
	cfg := config.Default()
	cfg.DataRoot = root
	cfg.DBPath = filepath.Join(root, "app.db")
	cfg.UploadsDir = filepath.Join(root, "uploads")
	cfg.StorageDir = filepath.Join(root, "storage")
	cfg.ExportsDir = filepath.Join(root, "exports")
	cfg.TmpDir = filepath.Join(root, "tmp")
	cfg.HTTPPort = 28181

	srv, err := app.New(cfg)
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	defer srv.Close()

	if err := srv.Reset(context.Background()); err != nil {
		t.Fatalf("reset: %v", err)
	}

	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	rows, err := db.Query(`select target_url from integrations order by id asc`)
	if err != nil {
		t.Fatalf("query integrations: %v", err)
	}
	defer rows.Close()

	want := "http://127.0.0.1:28181/api/system/about"
	for rows.Next() {
		var got string
		if err := rows.Scan(&got); err != nil {
			t.Fatalf("scan integration target: %v", err)
		}
		if got != want {
			t.Fatalf("target_url = %q, want %q", got, want)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate integrations: %v", err)
	}
}
