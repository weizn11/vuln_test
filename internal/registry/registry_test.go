package registry

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/policy"
	appRuntime "github.com/weizn11/atlas-local-docs/internal/runtime"
)

func TestBuiltInEnginesRenderDocumentTitle(t *testing.T) {
	root := t.TempDir()
	cfg := config.Config{
		DataRoot: root, DBPath: filepath.Join(root, "app.db"),
		UploadsDir: filepath.Join(root, "uploads"), StorageDir: filepath.Join(root, "storage"),
		ExportsDir: filepath.Join(root, "exports"), TmpDir: filepath.Join(root, "tmp"),
	}
	if err := appRuntime.EnsureRuntimePaths(cfg); err != nil {
		t.Fatal(err)
	}
	document := domain.Document{Title: "Quarterly Brief"}
	for _, driver := range []string{SandboxDriver, CompatDriver} {
		t.Run(driver, func(t *testing.T) {
			engine, err := Resolve(driver)
			if err != nil {
				t.Fatal(err)
			}
			content, err := engine.Render(context.Background(), cfg, document, policy.Settings{Driver: driver, UseSandbox: true})
			if err != nil {
				t.Fatal(err)
			}
			if got, want := string(content), "title=Quarterly Brief\n"; got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestRegistryResolvesRuntimeFactory(t *testing.T) {
	registry := New()
	if _, err := registry.Resolve("missing"); err == nil {
		t.Fatal("expected an unknown driver error")
	}
	if err := registry.Register("custom", func() Engine { return sandboxEngine{} }); err != nil {
		t.Fatal(err)
	}
	if engine, err := registry.Resolve("custom"); err != nil || engine == nil {
		t.Fatalf("custom factory did not resolve: %v", err)
	}
}
