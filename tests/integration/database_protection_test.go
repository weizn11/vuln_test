package integration_test

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/app"
	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/imports"
	"github.com/weizn11/atlas-local-docs/internal/jobs"
	appRuntime "github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
)

func TestBusinessWritesProtectDatabaseAliases(t *testing.T) {
	cfg := protectedConfig(t)
	regular := filepath.Join(cfg.UploadsDir, "regular.txt")
	if err := appRuntime.WriteBusinessFile(cfg, regular, bytes.NewBufferString("ok")); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(regular); err != nil || string(data) != "ok" {
		t.Fatalf("regular write = %q, %v", data, err)
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		t.Run(suffix, func(t *testing.T) {
			target := cfg.DBPath + suffix
			if suffix != "" {
				if err := os.WriteFile(target, []byte("sentinel"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			before, err := os.ReadFile(target)
			if err != nil {
				t.Fatal(err)
			}
			alias := filepath.Join(cfg.UploadsDir, "alias"+suffix)
			if err := os.Symlink(target, alias); err != nil {
				t.Fatal(err)
			}
			if err := appRuntime.WriteBusinessFile(cfg, alias, bytes.NewBufferString("replacement")); err == nil {
				t.Fatal("symlink write accepted")
			}
			after, _ := os.ReadFile(target)
			if !bytes.Equal(before, after) {
				t.Fatal("database file changed")
			}
		})
	}
}

func TestResetRefusesRunningServer(t *testing.T) {
	cfg := protectedConfig(t)
	cfg.HTTPPort, cfg.GRPCPort = 28283, 29293
	svc, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx) }()
	defer func() { cancel(); <-done; svc.Close() }()
	waitForServer(t, &http.Client{Timeout: time.Second}, cfg.BaseURL()+"/api/system/about")
	other, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if err := other.Reset(context.Background()); err == nil {
		t.Fatal("reset accepted while server is running")
	}
}

func protectedConfig(t *testing.T) config.Config {
	t.Helper()
	cfg := config.Default()
	cfg.DataRoot = t.TempDir()
	cfg.DBPath = filepath.Join(cfg.DataRoot, "app.db")
	cfg.StorageDir = filepath.Join(cfg.DataRoot, "storage")
	cfg.UploadsDir = filepath.Join(cfg.DataRoot, "uploads")
	cfg.ExportsDir = filepath.Join(cfg.DataRoot, "exports")
	cfg.TmpDir = filepath.Join(cfg.DataRoot, "tmp")
	svc, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Reset(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := svc.Close(); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestImportKeepsEmptyDirectories(t *testing.T) {
	cfg := protectedConfig(t)
	var archive bytes.Buffer
	w := zip.NewWriter(&archive)
	if _, err := w.Create("empty/"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	key := "uploads/input.zip"
	if err := os.WriteFile(filepath.Join(cfg.DataRoot, key), archive.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := imports.UnpackArchive(cfg, domain.ImportBatch{ID: "batch", StagingKey: key}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(cfg.UploadsDir, "batch", "empty"))
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() {
		t.Fatal("empty zip entry is not a directory")
	}
}

func TestNormalExportPreservesDatabase(t *testing.T) {
	cfg := protectedConfig(t)
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	job := jobs.NewExportJob("ws-atlas", "doc-atlas-1", "m-user-ethan", "txt", "portable", map[string]any{"output_name": "weekly.txt"})
	if err := store.CreateExportJob(db, job); err != nil {
		t.Fatal(err)
	}
	_, err = jobs.RunExport(context.Background(), db, cfg, &processingv1.RunExportRequest{
		JobId: job.ID, WorkspaceSlug: "atlas-research", Parameters: map[string]string{"output_name": "weekly.txt"},
	})
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	header := make([]byte, 16)
	if _, err := f.Read(header); err != nil {
		t.Fatal(err)
	}
	if string(header) != "SQLite format 3\x00" {
		t.Fatalf("unexpected database header: %q", header)
	}
}
