package runtime_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/weizn11/atlas-local-docs/internal/config"
	appRuntime "github.com/weizn11/atlas-local-docs/internal/runtime"
)

func TestRunProgramPassesSeparateArguments(t *testing.T) {
	cfg := newTestConfig(t)
	out, err := appRuntime.RunProgram(context.Background(), cfg, "/bin/echo", "quarterly report.txt", "$HOME", "*")
	if err != nil {
		t.Fatalf("RunProgram: %v: %s", err, out)
	}
	if want := "quarterly report.txt $HOME *\n"; string(out) != want {
		t.Fatalf("output = %q, want %q", out, want)
	}
}

func TestRunCommandRetainsScriptSupport(t *testing.T) {
	cfg := newTestConfig(t)
	out, err := appRuntime.RunCommand(context.Background(), cfg, `printf '%s\n' 'script-output'`)
	if err != nil {
		t.Fatalf("RunCommand: %v: %s", err, out)
	}
	if want := "script-output\n"; string(out) != want {
		t.Fatalf("output = %q, want %q", out, want)
	}
}

func TestRunProgramUsesBusinessWriteSandbox(t *testing.T) {
	cfg := newTestConfig(t)
	inside := filepath.Join(cfg.TmpDir, "reports", "draft")
	out, err := appRuntime.RunProgram(context.Background(), cfg, "/bin/mkdir", "-p", "--", inside)
	if err != nil {
		t.Fatalf("create business directory: %v: %s", err, out)
	}
	if info, err := os.Stat(inside); err != nil || !info.IsDir() {
		t.Fatalf("business directory: %v", err)
	}

	outside := filepath.Join(t.TempDir(), "outside")
	out, err = appRuntime.RunProgram(context.Background(), cfg, "/bin/mkdir", "-p", "--", outside)
	if err == nil {
		t.Fatalf("directory outside business storage was created: %s", out)
	}
	if _, statErr := os.Stat(outside); !os.IsNotExist(statErr) {
		t.Fatalf("outside directory stat error = %v", statErr)
	}
}

func TestSaveUploadedFile(t *testing.T) {
	cfg := newTestConfig(t)
	content := bytes.Repeat([]byte("0123456789abcdef"), 8192)
	target, size, err := appRuntime.SaveUploadedFile(cfg, cfg.UploadsDir, "report.bin", bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	if size != int64(len(content)) {
		t.Fatalf("size = %d, want %d", size, len(content))
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, content) {
		t.Fatal("saved content differs from source")
	}
}

func newTestConfig(t *testing.T) config.Config {
	t.Helper()
	root := t.TempDir()
	cfg := config.Default()
	cfg.DataRoot = root
	cfg.DBPath = filepath.Join(root, "app.db")
	cfg.UploadsDir = filepath.Join(root, "uploads")
	cfg.StorageDir = filepath.Join(root, "storage")
	cfg.ExportsDir = filepath.Join(root, "exports")
	cfg.TmpDir = filepath.Join(root, "tmp")
	if err := appRuntime.EnsureRuntimePaths(cfg); err != nil {
		t.Fatal(err)
	}
	return cfg
}
