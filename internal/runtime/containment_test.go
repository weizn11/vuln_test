package runtime_test

import (
	"os"
	"path/filepath"
	"testing"

	appRuntime "github.com/weizn11/atlas-local-docs/internal/runtime"
)

func TestPathWithin(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	outside := filepath.Join(base, "outside")
	for _, dir := range []string{filepath.Join(root, "nested"), outside} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "document.txt"), []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	links := map[string]string{
		filepath.Join(root, "shared"):             outside,
		filepath.Join(outside, "current"):         root,
		filepath.Join(root, "pending-report.txt"): filepath.Join(outside, "pending-report.txt"),
	}
	for name, target := range links {
		if err := os.Symlink(target, name); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name   string
		root   string
		target string
		want   bool
	}{
		{name: "same directory", root: root, target: root, want: true},
		{name: "file", root: root, target: filepath.Join(root, "document.txt"), want: true},
		{name: "cleaned path", root: root, target: filepath.Join(root, "nested", "..", "document.txt"), want: true},
		{name: "new file", root: root, target: filepath.Join(root, "nested", "new.txt"), want: true},
		{name: "parent", root: root, target: base, want: false},
		{name: "similar sibling name", root: root, target: root + "-archive", want: false},
		{name: "outside", root: root, target: filepath.Join(outside, "document.txt"), want: false},
		{name: "linked directory", root: root, target: filepath.Join(root, "shared", "new.txt"), want: false},
		{name: "link to root", root: root, target: filepath.Join(outside, "current", "document.txt"), want: true},
		{name: "pending linked file", root: root, target: filepath.Join(root, "pending-report.txt"), want: false},
		{name: "new root", root: filepath.Join(base, "future"), target: filepath.Join(base, "future", "nested", "new.txt"), want: true},
		{name: "new root sibling", root: filepath.Join(base, "future"), target: filepath.Join(base, "future-old", "new.txt"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := appRuntime.PathWithin(tt.root, tt.target)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("PathWithin(%q, %q) = %v, want %v", tt.root, tt.target, got, tt.want)
			}
		})
	}
}
