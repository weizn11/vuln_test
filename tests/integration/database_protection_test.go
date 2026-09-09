package integration_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/wayne/vuln_test/internal/app"
	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/domain"
	"github.com/wayne/vuln_test/internal/imports"
	"github.com/wayne/vuln_test/internal/jobs"
	appRuntime "github.com/wayne/vuln_test/internal/runtime"
	"github.com/wayne/vuln_test/internal/store"
	processingv1 "github.com/wayne/vuln_test/proto/processing/v1"
	"golang.org/x/sys/unix"
)

func TestBusinessWritesProtectDatabaseAliases(t *testing.T) {
	cfg := protectedConfig(t)
	regular := filepath.Join(cfg.UploadsDir, "regular.txt")
	if err := appRuntime.WriteBusinessFile(cfg, regular, bytes.NewBufferString("ok")); err != nil {
		t.Fatalf("business write failed: %v", err)
	}
	if data, err := os.ReadFile(regular); err != nil || string(data) != "ok" {
		t.Fatalf("business write content = %q, %v", data, err)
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
			if err := appRuntime.WriteBusinessFile(cfg, alias, bytes.NewBufferString("broken")); err == nil {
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

func TestArtifactReadPreservesDatabaseLock(t *testing.T) {
	if target := os.Getenv("VT_LOCK_PROBE"); target != "" {
		f, err := os.OpenFile(target, os.O_RDWR, 0)
		if err != nil {
			os.Exit(2)
		}
		lock := unix.Flock_t{Type: unix.F_WRLCK, Whence: 0, Start: 0, Len: 1}
		err = unix.FcntlFlock(f.Fd(), unix.F_SETLK, &lock)
		if err == nil {
			os.Exit(3)
		}
		if !errors.Is(err, unix.EACCES) && !errors.Is(err, unix.EAGAIN) {
			os.Exit(4)
		}
		os.Exit(0)
	}
	cfg := protectedConfig(t)
	f, err := os.OpenFile(cfg.DBPath, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lock := unix.Flock_t{Type: unix.F_WRLCK, Whence: 0, Start: 0, Len: 1}
	if err := unix.FcntlFlock(f.Fd(), unix.F_SETLK, &lock); err != nil {
		t.Fatal(err)
	}
	data, err := jobs.ReadArtifact(cfg, "app.db")
	if err != nil || !bytes.HasPrefix(data, []byte("SQLite format 3")) {
		t.Fatalf("read: %v", err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestArtifactReadPreservesDatabaseLock$")
	cmd.Env = append(os.Environ(), "VT_LOCK_PROBE="+cfg.DBPath)
	if err := cmd.Run(); err != nil {
		t.Fatalf("file read released the database lock: %v", err)
	}
}

func TestImportCannotOverwriteDatabase(t *testing.T) {
	cfg := protectedConfig(t)
	before, err := os.ReadFile(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	var archive bytes.Buffer
	w := zip.NewWriter(&archive)
	f, err := w.Create("../../app.db")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("broken")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	key := "uploads/input.zip"
	if err := os.WriteFile(filepath.Join(cfg.DataRoot, key), archive.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = imports.UnpackArchive(cfg, domain.ImportBatch{ID: "batch", StagingKey: key})
	if err == nil {
		t.Error("database overwrite was accepted")
	}
	after, err := os.ReadFile(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("database was overwritten")
	}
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

func TestExportCommandCannotOverwriteDatabase(t *testing.T) {
	cfg := protectedConfig(t)
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	job := jobs.NewExportJob("ws-atlas", "doc-atlas-1", "m-user-ethan", "txt", "default", nil)
	if err := store.CreateExportJob(db, job); err != nil {
		t.Fatal(err)
	}
	_, err = jobs.RunExport(context.Background(), db, cfg, &processingv1.RunExportRequest{
		JobId: job.ID, WorkspaceSlug: "atlas-research",
		Parameters: map[string]string{"post_process": "printf broken > '" + cfg.DBPath + "'; printf proof > '" + filepath.Join(cfg.TmpDir, "proof.txt") + "'"},
	})
	if err != nil {
		t.Fatal(err)
	}
	proof, err := os.ReadFile(filepath.Join(cfg.TmpDir, "proof.txt"))
	if err != nil || string(proof) != "proof" {
		t.Fatalf("command no longer works: %q %v", proof, err)
	}
	header := make([]byte, 16)
	f, err := os.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.Read(header); err != nil {
		t.Fatal(err)
	}
	if string(header) != "SQLite format 3\x00" {
		t.Fatalf("command overwrote database: %q", header)
	}
}
