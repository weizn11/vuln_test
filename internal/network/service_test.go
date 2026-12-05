package network

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/weizn11/atlas-local-docs/internal/store"
)

func TestSummaryForPrivateAndLoopbackClients(t *testing.T) {
	db := openSummaryDB(t)
	for _, clientIP := range []string{"10.20.30.40", "127.0.0.1", "fd00::8"} {
		t.Run(clientIP, func(t *testing.T) {
			item, err := NewService(db, clientIP).Summary("atlas-research")
			if err != nil {
				t.Fatal(err)
			}
			if item.WorkspaceID != "ws-atlas" || item.Slug != "atlas-research" {
				t.Fatalf("unexpected workspace summary: %+v", item)
			}
			if item.Name != "Atlas Research" || item.Status != "active" {
				t.Fatalf("unexpected workspace metadata: %+v", item)
			}
			if item.DocumentCount != 2 || item.LatestTitle != "Release Notes" {
				t.Fatalf("unexpected document summary: %+v", item)
			}
		})
	}
}

func TestSummaryRejectsPublicClient(t *testing.T) {
	db := openSummaryDB(t)
	_, err := NewService(db, "203.0.113.40").Summary("atlas-research")
	if !errors.Is(err, ErrNotInternal) {
		t.Fatalf("Summary() error = %v, want ErrNotInternal", err)
	}
}

func openSummaryDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if err := store.Migrate(db); err != nil {
		db.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`
		insert into workspaces (id, slug, name, status, created_at)
		values ('ws-atlas', 'atlas-research', 'Atlas Research', 'active', '2026-01-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	statements := []string{
		`insert into documents (id, workspace_id, slug, title, body_source, owner_membership_id, visibility, status, created_at, updated_at)
		 values ('doc-1', 'ws-atlas', 'partner-notes', 'Partner Notes', '', 'member-1', 'workspace', 'published', '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z')`,
		`insert into documents (id, workspace_id, slug, title, body_source, owner_membership_id, visibility, status, created_at, updated_at)
		 values ('doc-2', 'ws-atlas', 'release-notes', 'Release Notes', '', 'member-1', 'workspace', 'published', '2026-01-02T00:00:00Z', '2026-01-03T00:00:00Z')`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	return db
}
