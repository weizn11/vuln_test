// Package callbacks issues delivery receipts and records signed partner callbacks.
package callbacks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/signing"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

const (
	// ShipmentDomain is the signing domain for shipment callbacks.
	ShipmentDomain   = "shipment.callback/v1"
	maxReferenceSize = 256
)

var (
	// ErrInvalidInput identifies callback fields that cannot be processed.
	ErrInvalidInput = errors.New("invalid callback input")
	// ErrInvalidSignature identifies a signature that does not match its callback.
	ErrInvalidSignature = errors.New("invalid callback signature")
)

// Receipt is the signed delivery reference returned to a workspace member.
type Receipt struct {
	DocumentID string `json:"document_id"`
	Reference  string `json:"reference"`
	Signature  string `json:"signature"`
}

// Event is an accepted partner callback persisted for a workspace.
type Event struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	DocumentID  string `json:"document_id"`
	Kind        string `json:"kind"`
	Reference   string `json:"reference"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

// Service coordinates receipt signing and callback persistence.
type Service struct {
	DB *sql.DB
}

// NewService creates a callback service backed by db.
func NewService(db *sql.DB) *Service {
	return &Service{DB: db}
}

// IssueReceipt signs a document reference for delivery confirmation.
func (s *Service) IssueReceipt(ctx context.Context, workspaceSlug, documentID, reference string) (Receipt, error) {
	_, secret, message, err := s.prepare(ctx, workspaceSlug, documentID, reference)
	if err != nil {
		return Receipt{}, err
	}
	return Receipt{
		DocumentID: documentID,
		Reference:  reference,
		Signature:  signing.Sign(secret, message),
	}, nil
}

// AcceptDelivery verifies and records a delivery callback.
func (s *Service) AcceptDelivery(ctx context.Context, workspaceSlug, documentID, reference, signature string) (Event, error) {
	return s.accept(ctx, workspaceSlug, documentID, reference, signature, "delivery", signing.Verify)
}

// AcceptShipment verifies and records a shipment callback in its signing domain.
func (s *Service) AcceptShipment(ctx context.Context, workspaceSlug, documentID, reference, signature string) (Event, error) {
	verify := func(secret string, message []byte, signature string) bool {
		return signing.VerifyDomain(secret, ShipmentDomain, message, signature)
	}
	return s.accept(ctx, workspaceSlug, documentID, reference, signature, "shipment", verify)
}

// GetEvent returns an event only when it belongs to workspaceSlug.
func (s *Service) GetEvent(ctx context.Context, workspaceSlug, eventID string) (Event, error) {
	if eventID == "" {
		return Event{}, fmt.Errorf("%w: event id is required", ErrInvalidInput)
	}
	if s == nil || s.DB == nil {
		return Event{}, errors.New("callback storage is not configured")
	}
	if err := ctx.Err(); err != nil {
		return Event{}, err
	}
	workspace, err := store.WorkspaceBySlug(s.DB, workspaceSlug)
	if err != nil {
		return Event{}, err
	}
	var event Event
	err = s.DB.QueryRowContext(ctx, `
		select id, workspace_id, document_id, kind, reference, status, created_at
		from callback_events
		where workspace_id = ? and id = ?
	`, workspace.ID, eventID).Scan(
		&event.ID, &event.WorkspaceID, &event.DocumentID, &event.Kind,
		&event.Reference, &event.Status, &event.CreatedAt,
	)
	if err != nil {
		return Event{}, err
	}
	return event, nil
}

type verifier func(secret string, message []byte, signature string) bool

func (s *Service) accept(ctx context.Context, workspaceSlug, documentID, reference, signature, kind string, verify verifier) (Event, error) {
	workspaceID, secret, message, err := s.prepare(ctx, workspaceSlug, documentID, reference)
	if err != nil {
		return Event{}, err
	}
	if !verify(secret, message, signature) {
		return Event{}, ErrInvalidSignature
	}
	event := Event{
		ID:          uuid.NewString(),
		WorkspaceID: workspaceID,
		DocumentID:  documentID,
		Kind:        kind,
		Reference:   reference,
		Status:      "accepted",
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	if _, err := s.DB.ExecContext(ctx, `
		insert into callback_events (id, workspace_id, document_id, kind, reference, status, created_at)
		values (?, ?, ?, ?, ?, ?, ?)
	`, event.ID, event.WorkspaceID, event.DocumentID, event.Kind, event.Reference, event.Status, event.CreatedAt); err != nil {
		return Event{}, fmt.Errorf("record callback event: %w", err)
	}
	return event, nil
}

func (s *Service) prepare(ctx context.Context, workspaceSlug, documentID, reference string) (string, string, []byte, error) {
	if reference == "" {
		return "", "", nil, fmt.Errorf("%w: reference is required", ErrInvalidInput)
	}
	if len(reference) > maxReferenceSize {
		return "", "", nil, fmt.Errorf("%w: reference exceeds 256 bytes", ErrInvalidInput)
	}
	if documentID == "" {
		return "", "", nil, fmt.Errorf("%w: document id is required", ErrInvalidInput)
	}
	if s == nil || s.DB == nil {
		return "", "", nil, errors.New("callback storage is not configured")
	}
	if err := ctx.Err(); err != nil {
		return "", "", nil, err
	}
	workspace, err := store.WorkspaceBySlug(s.DB, workspaceSlug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", nil, fmt.Errorf("%w: workspace not found", ErrInvalidInput)
		}
		return "", "", nil, fmt.Errorf("load callback workspace: %w", err)
	}
	if _, err := store.GetDocumentForWorkspace(s.DB, workspace.ID, documentID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", nil, fmt.Errorf("%w: document not found", ErrInvalidInput)
		}
		return "", "", nil, fmt.Errorf("load callback document: %w", err)
	}
	integration, err := store.GetIntegrationForWorkspace(s.DB, workspaceSlug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", nil, fmt.Errorf("%w: integration secret is unavailable", ErrInvalidInput)
		}
		return "", "", nil, fmt.Errorf("load callback integration: %w", err)
	}
	if integration.SharedSecret == "" {
		return "", "", nil, fmt.Errorf("%w: integration secret is unavailable", ErrInvalidInput)
	}
	message := signing.Message(workspace.ID, documentID, reference)
	return workspace.ID, integration.SharedSecret, message, nil
}
