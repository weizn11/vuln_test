package auditlog

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

const (
	defaultListLimit = 50
	maxListLimit     = 200
)

// Event describes an action recorded for a workspace resource.
type Event struct {
	ID                string `json:"id"`
	WorkspaceID       string `json:"workspace_id"`
	ActorMembershipID string `json:"actor_membership_id"`
	Action            string `json:"action"`
	ResourceID        string `json:"resource_id"`
	Detail            string `json:"detail"`
	CreatedAt         string `json:"created_at"`
}

// Service stores and retrieves workspace audit events.
type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// Record persists an event, assigning its identifier and timestamp when omitted.
func (s *Service) Record(ctx context.Context, event Event) error {
	if event.ID == "" {
		event.ID = uuid.NewString()
	}
	if event.CreatedAt == "" {
		event.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	_, err := s.db.ExecContext(ctx, `
		insert into audit_events (
			id, workspace_id, actor_membership_id, action, resource_id, detail, created_at
		) values (?, ?, ?, ?, ?, ?, ?)
	`, event.ID, event.WorkspaceID, event.ActorMembershipID, event.Action, event.ResourceID, event.Detail, event.CreatedAt)
	return err
}

// List returns the newest events for a workspace.
func (s *Service) List(ctx context.Context, workspaceID string, limit int) ([]Event, error) {
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}
	rows, err := s.db.QueryContext(ctx, `
		select id, workspace_id, actor_membership_id, action, resource_id, detail, created_at
		from audit_events
		where workspace_id = ?
		order by created_at desc, id desc
		limit ?
	`, workspaceID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Event, 0)
	for rows.Next() {
		var item Event
		if err := rows.Scan(
			&item.ID,
			&item.WorkspaceID,
			&item.ActorMembershipID,
			&item.Action,
			&item.ResourceID,
			&item.Detail,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
