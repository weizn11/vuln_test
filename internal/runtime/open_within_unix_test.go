//go:build linux || darwin

package runtime

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenRegularWithinReadsNestedFile(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	want := []byte("shared library content")
	if err := os.WriteFile(filepath.Join(root, "nested", "note.txt"), want, 0o644); err != nil {
		t.Fatal(err)
	}
	file, err := OpenRegularWithin(root, "nested/note.txt")
	if err != nil {
		t.Fatal(err)
	}
	got, readErr := io.ReadAll(file)
	closeErr := file.Close()
	if readErr != nil {
		t.Fatal(readErr)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	if string(got) != string(want) {
		t.Fatalf("content = %q, want %q", got, want)
	}
}

func TestOpenRegularWithinRejectsLinks(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "nested", "note.txt"), []byte("note"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("nested", "note.txt"), filepath.Join(root, "file-link")); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenRegularWithin(root, "file-link"); err == nil {
		t.Fatal("expected file link to be rejected")
	}
	if err := os.Symlink("nested", filepath.Join(root, "directory-link")); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenRegularWithin(root, "directory-link/note.txt"); err == nil {
		t.Fatal("expected directory link to be rejected")
	}
}
