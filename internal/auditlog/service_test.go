package auditlog

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

func TestRecordAndList(t *testing.T) {
	db := openAuditDB(t)
	service := NewService(db)
	ctx := context.Background()

	older := Event{
		WorkspaceID:       "ws-alpha",
		ActorMembershipID: "member-1",
		Action:            "document.updated",
		ResourceID:        "doc-1",
		Detail:            "Updated the document title",
		CreatedAt:         "2026-02-03T09:00:00Z",
	}
	newer := Event{
		WorkspaceID:       "ws-alpha",
		ActorMembershipID: "member-2",
		Action:            "document.published",
		ResourceID:        "doc-2",
		Detail:            "Published revision 4",
		CreatedAt:         "2026-02-03T10:00:00Z",
	}
	otherWorkspace := Event{
		WorkspaceID:       "ws-beta",
		ActorMembershipID: "member-3",
		Action:            "document.viewed",
		ResourceID:        "doc-3",
		Detail:            "Viewed the partner brief",
		CreatedAt:         "2026-02-03T11:00:00Z",
	}
	for _, event := range []Event{older, otherWorkspace, newer} {
		if err := service.Record(ctx, event); err != nil {
			t.Fatalf("record event: %v", err)
		}
	}

	items, err := service.List(ctx, "ws-alpha", 50)
	if err != nil {
		t.Fatalf("list events: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d events, want 2", len(items))
	}
	for i, want := range []Event{newer, older} {
		got := items[i]
		if _, err := uuid.Parse(got.ID); err != nil {
			t.Fatalf("event %d has invalid ID %q: %v", i, got.ID, err)
		}
		if got.WorkspaceID != want.WorkspaceID ||
			got.ActorMembershipID != want.ActorMembershipID ||
			got.Action != want.Action ||
			got.ResourceID != want.ResourceID ||
			got.Detail != want.Detail ||
			got.CreatedAt != want.CreatedAt {
			t.Fatalf("event %d = %+v, want fields from %+v", i, got, want)
		}
	}

	otherItems, err := service.List(ctx, "ws-beta", 50)
	if err != nil {
		t.Fatalf("list second workspace: %v", err)
	}
	if len(otherItems) != 1 || otherItems[0].ResourceID != "doc-3" {
		t.Fatalf("unexpected second workspace events: %+v", otherItems)
	}
}

func TestRecordAssignsIDAndTimestamp(t *testing.T) {
	db := openAuditDB(t)
	service := NewService(db)
	ctx := context.Background()

	if err := service.Record(ctx, Event{
		WorkspaceID: "ws-alpha",
		Action:      "workspace.reviewed",
	}); err != nil {
		t.Fatalf("record event: %v", err)
	}
	items, err := service.List(ctx, "ws-alpha", 1)
	if err != nil {
		t.Fatalf("list events: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d events, want 1", len(items))
	}
	if _, err := uuid.Parse(items[0].ID); err != nil {
		t.Fatalf("invalid generated ID %q: %v", items[0].ID, err)
	}
	createdAt, err := time.Parse(time.RFC3339, items[0].CreatedAt)
	if err != nil {
		t.Fatalf("invalid created_at %q: %v", items[0].CreatedAt, err)
	}
	if items[0].CreatedAt != createdAt.UTC().Format(time.RFC3339) {
		t.Fatalf("created_at is not in UTC RFC3339 format: %q", items[0].CreatedAt)
	}
}

func TestListLimit(t *testing.T) {
	db := openAuditDB(t)
	service := NewService(db)
	ctx := context.Background()
	start := time.Date(2026, time.February, 3, 9, 0, 0, 0, time.UTC)

	for i := 0; i < 205; i++ {
		event := Event{
			WorkspaceID: "ws-alpha",
			Action:      "document.viewed",
			ResourceID:  "doc-1",
			CreatedAt:   start.Add(time.Duration(i) * time.Second).Format(time.RFC3339),
		}
		if err := service.Record(ctx, event); err != nil {
			t.Fatalf("record event %d: %v", i, err)
		}
	}

	for _, test := range []struct {
		name  string
		limit int
		want  int
	}{
		{name: "default", limit: 0, want: 50},
		{name: "requested", limit: 7, want: 7},
		{name: "maximum", limit: 500, want: 200},
	} {
		t.Run(test.name, func(t *testing.T) {
			items, err := service.List(ctx, "ws-alpha", test.limit)
			if err != nil {
				t.Fatalf("list events: %v", err)
			}
			if len(items) != test.want {
				t.Fatalf("got %d events, want %d", len(items), test.want)
			}
		})
	}
}

func openAuditDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec(`
		create table audit_events (
			id text primary key,
			workspace_id text not null,
			actor_membership_id text not null default '',
			action text not null,
			resource_id text not null default '',
			detail text not null default '',
			created_at text not null
		)
	`)
	if err != nil {
		t.Fatalf("create audit table: %v", err)
	}
	return db
}
