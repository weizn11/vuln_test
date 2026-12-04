package integration_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func assertCount(t *testing.T, db *sql.DB, query string, expected int) {
	t.Helper()
	var got int
	if err := db.QueryRow(query).Scan(&got); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	if got != expected {
		t.Fatalf("query %q returned %d, want %d", query, got, expected)
	}
}

func assertAtLeast(t *testing.T, db *sql.DB, query string, expected int) {
	t.Helper()
	var got int
	if err := db.QueryRow(query).Scan(&got); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	if got < expected {
		t.Fatalf("query %q returned %d, want at least %d", query, got, expected)
	}
}

func assertNotExists(t *testing.T, target string) {
	t.Helper()
	if _, err := os.Stat(target); err == nil {
		t.Fatalf("expected %s to be removed", target)
	}
}

func mustWriteFixture(t *testing.T, target string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(target), err)
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", target, err)
	}
}
