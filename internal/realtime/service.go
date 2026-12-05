// Package realtime delivers workspace events over server-sent event streams.
package realtime

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/eventbus"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

const (
	documentCreatedTopic   = "document.created"
	membershipChangedTopic = "membership.changed"
)

var errFlushUnsupported = errors.New("response streaming is unsupported")

// Service delivers events from a bus and uses the database for access reviews.
type Service struct {
	db  *sql.DB
	bus *eventbus.Bus
}

// NewService creates a realtime service. A nil bus selects the process-wide bus.
func NewService(db *sql.DB, bus *eventbus.Bus) *Service {
	if bus == nil {
		bus = eventbus.Default()
	}
	return &Service{db: db, bus: bus}
}

// Stream delivers document events for one workspace until the context ends.
// Membership is intentionally not queried again after streaming starts.
func (s *Service) Stream(ctx context.Context, w http.ResponseWriter, userID, workspaceSlug, workspaceID string) error {
	return s.stream(ctx, w, userID, workspaceSlug, workspaceID, false)
}

// ReviewedStream verifies the user's active membership before every document
// delivery and whenever a membership change is observed in the workspace.
func (s *Service) ReviewedStream(ctx context.Context, w http.ResponseWriter, userID, workspaceSlug, workspaceID string) error {
	return s.stream(ctx, w, userID, workspaceSlug, workspaceID, true)
}

func (s *Service) stream(ctx context.Context, w http.ResponseWriter, userID, workspaceSlug, workspaceID string, reviewed bool) error {
	if ctx == nil {
		ctx = context.Background()
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		return errFlushUnsupported
	}

	documents := make(chan eventbus.Event, 32)
	unsubscribeDocuments := s.bus.Subscribe(documentCreatedTopic, func(event eventbus.Event) {
		if event.WorkspaceID != workspaceID {
			return
		}
		select {
		case documents <- event:
		case <-ctx.Done():
		default:
		}
	})
	defer unsubscribeDocuments()

	membershipChanges := make(chan struct{}, 1)
	unsubscribeMemberships := func() {}
	if reviewed {
		unsubscribeMemberships = s.bus.Subscribe(membershipChangedTopic, func(event eventbus.Event) {
			if event.WorkspaceID != workspaceID || !membershipEventMatchesUser(event, userID) {
				return
			}
			select {
			case membershipChanges <- struct{}{}:
			case <-ctx.Done():
			default:
			}
		})
	}
	defer unsubscribeMemberships()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-membershipChanges:
			if !s.hasActiveMembership(userID, workspaceSlug, workspaceID) {
				return writeRevoked(w, flusher)
			}
		case event := <-documents:
			if ctx.Err() != nil {
				return nil
			}
			if reviewed && !s.hasActiveMembership(userID, workspaceSlug, workspaceID) {
				return writeRevoked(w, flusher)
			}
			if err := writeDocument(w, flusher, event); err != nil {
				return err
			}
		}
	}
}

func (s *Service) hasActiveMembership(userID, workspaceSlug, workspaceID string) bool {
	if s == nil || s.db == nil {
		return false
	}
	membership, err := store.MembershipForWorkspace(s.db, userID, workspaceSlug)
	return err == nil && membership.Status == "active" && membership.UserID == userID && membership.WorkspaceID == workspaceID
}

func membershipEventMatchesUser(event eventbus.Event, userID string) bool {
	if event.Data != nil {
		if value, exists := event.Data["user_id"]; exists {
			id, ok := value.(string)
			return ok && id == userID
		}
	}
	// Publishers that use ActorID for the affected member need no Data entry.
	return event.ActorID == "" || event.ActorID == userID
}

func writeDocument(w http.ResponseWriter, flusher http.Flusher, event eventbus.Event) error {
	payload := make(map[string]any, len(event.Data)+4)
	for _, key := range []string{
		"title",
		"slug",
		"workspace_slug",
		"status",
		"visibility",
		"version",
		"template_id",
		"owner_membership_id",
		"created_at",
		"updated_at",
	} {
		if value, ok := event.Data[key]; ok {
			payload[key] = value
		}
	}
	payload["topic"] = event.Topic
	payload["workspace_id"] = event.WorkspaceID
	payload["document_id"] = event.DocumentID
	payload["actor_id"] = event.ActorID
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode document event: %w", err)
	}
	if _, err := fmt.Fprintf(w, "data: %s\n\n", encoded); err != nil {
		return fmt.Errorf("write document event: %w", err)
	}
	flusher.Flush()
	return nil
}

func writeRevoked(w http.ResponseWriter, flusher http.Flusher) error {
	if _, err := fmt.Fprint(w, "event: revoked\ndata: {\"reason\":\"membership changed\"}\n\n"); err != nil {
		return fmt.Errorf("write access review event: %w", err)
	}
	flusher.Flush()
	return nil
}
