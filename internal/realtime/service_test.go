package realtime

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/eventbus"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

const (
	testWorkspaceID   = "ws-atlas"
	testWorkspaceSlug = "atlas-research"
	testUserID        = "user-ethan"
)

type notifyingRecorder struct {
	*httptest.ResponseRecorder
	wrote chan struct{}
	once  sync.Once
}

func newNotifyingRecorder() *notifyingRecorder {
	return &notifyingRecorder{ResponseRecorder: httptest.NewRecorder(), wrote: make(chan struct{})}
}

func (r *notifyingRecorder) Write(p []byte) (int, error) {
	n, err := r.ResponseRecorder.Write(p)
	r.once.Do(func() { close(r.wrote) })
	return n, err
}

func TestStreamDeliversWorkspaceDocumentAndStopsOnCancel(t *testing.T) {
	db := newRealtimeTestDB(t)
	bus := eventbus.New()
	service := NewService(db, bus)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	recorder := newNotifyingRecorder()
	done := make(chan error, 1)
	go func() {
		done <- service.Stream(ctx, recorder, testUserID, testWorkspaceSlug, testWorkspaceID)
	}()

	publish := func() {
		bus.Publish(eventbus.Event{
			Topic: documentCreatedTopic, WorkspaceID: "ws-other", DocumentID: "doc-other",
			ActorID: "user-other", Data: map[string]any{"title": "Other workspace"},
		})
		bus.Publish(eventbus.Event{
			Topic: documentCreatedTopic, WorkspaceID: testWorkspaceID, DocumentID: "doc-1",
			ActorID: testUserID, Data: map[string]any{"title": "Partner Notes", "slug": "partner-notes"},
		})
	}
	waitForDocument(t, recorder.wrote, publish, cancel, done)
	cancel()
	waitForStream(t, done)

	body := recorder.Body.String()
	if strings.Contains(body, "doc-other") || strings.Contains(body, "Other workspace") {
		t.Fatalf("stream contains an unrelated workspace event: %q", body)
	}
	frame := strings.Split(body, "\n\n")[0]
	if !strings.HasPrefix(frame, "data: ") {
		t.Fatalf("first SSE frame = %q, want JSON data", frame)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(strings.TrimPrefix(frame, "data: ")), &payload); err != nil {
		t.Fatalf("decode event data: %v", err)
	}
	for key, want := range map[string]string{
		"topic": documentCreatedTopic, "workspace_id": testWorkspaceID,
		"document_id": "doc-1", "actor_id": testUserID,
		"title": "Partner Notes", "slug": "partner-notes",
	} {
		if got := payload[key]; got != want {
			t.Errorf("payload[%q] = %#v, want %q", key, got, want)
		}
	}
}

func TestReviewedStreamClosesAfterMembershipChange(t *testing.T) {
	db := newRealtimeTestDB(t)
	bus := eventbus.New()
	service := NewService(db, bus)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	recorder := newNotifyingRecorder()
	done := make(chan error, 1)
	go func() {
		done <- service.ReviewedStream(ctx, recorder, testUserID, testWorkspaceSlug, testWorkspaceID)
	}()

	publish := func() {
		bus.Publish(eventbus.Event{
			Topic: documentCreatedTopic, WorkspaceID: testWorkspaceID, DocumentID: "doc-1",
			ActorID: testUserID, Data: map[string]any{"title": "Partner Notes"},
		})
	}
	waitForDocument(t, recorder.wrote, publish, cancel, done)

	if _, err := db.Exec(`update memberships set status = 'revoked' where id = 'membership-ethan'`); err != nil {
		t.Fatalf("update membership: %v", err)
	}
	bus.Publish(eventbus.Event{
		Topic: membershipChangedTopic, WorkspaceID: testWorkspaceID, ActorID: testUserID,
		Data: map[string]any{"user_id": testUserID},
	})
	waitForStream(t, done)

	const closingFrame = "event: revoked\ndata: {\"reason\":\"membership changed\"}\n\n"
	if body := recorder.Body.String(); !strings.HasSuffix(body, closingFrame) {
		t.Fatalf("stream body = %q, want closing frame %q", body, closingFrame)
	}
}

func waitForDocument(t *testing.T, wrote <-chan struct{}, publish func(), cancel context.CancelFunc, done <-chan error) {
	t.Helper()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-wrote:
			return
		case <-ticker.C:
			publish()
		case err := <-done:
			t.Fatalf("stream ended before document delivery: %v", err)
		case <-timer.C:
			cancel()
			t.Fatal("timed out waiting for document delivery")
		}
	}
}

func waitForStream(t *testing.T, done <-chan error) {
	t.Helper()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("stream returned an error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for stream to close")
	}
}

func newRealtimeTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	if _, err := db.Exec(`insert into workspaces (id, slug, name, status, created_at) values (?, ?, 'Atlas Research', 'active', '2026-01-01T00:00:00Z')`, testWorkspaceID, testWorkspaceSlug); err != nil {
		t.Fatalf("create workspace: %v", err)
	}
	if _, err := db.Exec(`insert into users (id, email, password_hash, display_name, status) values (?, 'ethan@atlas.local', 'hash', 'Ethan Cole', 'active')`, testUserID); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := store.CreateMembership(db, domain.Membership{
		ID: "membership-ethan", WorkspaceID: testWorkspaceID, UserID: testUserID, Role: "editor",
	}); err != nil {
		t.Fatalf("create membership: %v", err)
	}
	return db
}

var _ http.ResponseWriter = (*notifyingRecorder)(nil)
