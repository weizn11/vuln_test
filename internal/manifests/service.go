// Package manifests signs partner manifest references and records verifications.
package manifests

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/signing"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

const maxReferenceSize = 512

var (
	// ErrInvalidInput identifies manifest fields that cannot be processed.
	ErrInvalidInput = errors.New("invalid manifest input")
	// ErrInvalidSignature identifies a signature that does not match its manifest.
	ErrInvalidSignature = errors.New("invalid manifest signature")
	// ErrKeyNotFound identifies an unknown or inactive signing key.
	ErrKeyNotFound = errors.New("signing key not found")
)

// Signature is a manifest reference signed by a workspace default key.
type Signature struct {
	KeyID     string `json:"key_id"`
	Reference string `json:"reference"`
	Signature string `json:"signature"`
}

// Verification is a verified manifest reference persisted for a workspace.
type Verification struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	KeyID       string `json:"key_id"`
	Reference   string `json:"reference"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

// Service coordinates manifest signing and verification persistence.
type Service struct {
	DB *sql.DB
}

// NewService creates a manifest service backed by db.
func NewService(db *sql.DB) *Service {
	return &Service{DB: db}
}

// CreateSignature signs reference with the current workspace default key.
func (s *Service) CreateSignature(ctx context.Context, workspaceSlug, reference string) (Signature, error) {
	if err := validateReference(reference); err != nil {
		return Signature{}, err
	}
	workspace, err := s.workspace(ctx, workspaceSlug)
	if err != nil {
		return Signature{}, err
	}
	key, err := s.defaultKey(ctx, workspace.ID)
	if err != nil {
		return Signature{}, err
	}
	message := signing.Message(key.WorkspaceID, key.ID, reference)
	return Signature{
		KeyID:     key.ID,
		Reference: reference,
		Signature: signing.Sign(key.Material, message),
	}, nil
}

// Verify checks a signature using its active key and records it in workspaceSlug.
func (s *Service) Verify(ctx context.Context, workspaceSlug, keyID, reference, signature string) (Verification, error) {
	return s.verify(ctx, workspaceSlug, keyID, reference, signature, false)
}

// VerifyScoped checks a signature using an active key from workspaceSlug.
func (s *Service) VerifyScoped(ctx context.Context, workspaceSlug, keyID, reference, signature string) (Verification, error) {
	return s.verify(ctx, workspaceSlug, keyID, reference, signature, true)
}

// List returns manifest verifications recorded for workspaceSlug.
func (s *Service) List(ctx context.Context, workspaceSlug string) ([]Verification, error) {
	workspace, err := s.workspace(ctx, workspaceSlug)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `
		select id, workspace_id, key_id, reference, status, created_at
		from manifest_verifications
		where workspace_id = ?
		order by created_at desc, id asc
	`, workspace.ID)
	if err != nil {
		return nil, fmt.Errorf("list manifest verifications: %w", err)
	}
	defer rows.Close()
	items := make([]Verification, 0)
	for rows.Next() {
		var item Verification
		if err := rows.Scan(
			&item.ID, &item.WorkspaceID, &item.KeyID,
			&item.Reference, &item.Status, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan manifest verification: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list manifest verifications: %w", err)
	}
	return items, nil
}

type signingKey struct {
	ID          string
	WorkspaceID string
	Material    string
}

func (s *Service) verify(ctx context.Context, workspaceSlug, keyID, reference, signature string, scoped bool) (Verification, error) {
	if workspaceSlug == "" {
		return Verification{}, fmt.Errorf("%w: workspace slug is required", ErrInvalidInput)
	}
	if keyID == "" {
		return Verification{}, fmt.Errorf("%w: key id is required", ErrInvalidInput)
	}
	if err := validateReference(reference); err != nil {
		return Verification{}, err
	}
	if signature == "" {
		return Verification{}, fmt.Errorf("%w: signature is required", ErrInvalidInput)
	}
	workspace, err := s.workspace(ctx, workspaceSlug)
	if err != nil {
		return Verification{}, err
	}
	key, err := s.key(ctx, workspace.ID, keyID, scoped)
	if err != nil {
		return Verification{}, err
	}
	message := signing.Message(key.WorkspaceID, key.ID, reference)
	if !signing.Verify(key.Material, message, signature) {
		return Verification{}, ErrInvalidSignature
	}
	item := Verification{
		ID:          uuid.NewString(),
		WorkspaceID: workspace.ID,
		KeyID:       key.ID,
		Reference:   reference,
		Status:      "verified",
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	if _, err := s.DB.ExecContext(ctx, `
		insert into manifest_verifications (id, workspace_id, key_id, reference, status, created_at)
		values (?, ?, ?, ?, ?, ?)
	`, item.ID, item.WorkspaceID, item.KeyID, item.Reference, item.Status, item.CreatedAt); err != nil {
		return Verification{}, fmt.Errorf("record manifest verification: %w", err)
	}
	return item, nil
}

func (s *Service) workspace(ctx context.Context, workspaceSlug string) (domain.Workspace, error) {
	if workspaceSlug == "" {
		return domain.Workspace{}, fmt.Errorf("%w: workspace slug is required", ErrInvalidInput)
	}
	if s == nil || s.DB == nil {
		return domain.Workspace{}, errors.New("manifest storage is not configured")
	}
	if err := ctx.Err(); err != nil {
		return domain.Workspace{}, err
	}
	workspace, err := store.WorkspaceBySlug(s.DB, workspaceSlug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Workspace{}, fmt.Errorf("%w: workspace not found", ErrInvalidInput)
		}
		return domain.Workspace{}, fmt.Errorf("load manifest workspace: %w", err)
	}
	return workspace, nil
}

func (s *Service) defaultKey(ctx context.Context, workspaceID string) (signingKey, error) {
	var key signingKey
	err := s.DB.QueryRowContext(ctx, `
		select id, workspace_id, key_material
		from signing_keys
		where workspace_id = ? and key_name = 'default' and active = 1
		limit 1
	`, workspaceID).Scan(&key.ID, &key.WorkspaceID, &key.Material)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return signingKey{}, ErrKeyNotFound
		}
		return signingKey{}, fmt.Errorf("load default signing key: %w", err)
	}
	return key, nil
}

func (s *Service) key(ctx context.Context, workspaceID, keyID string, scoped bool) (signingKey, error) {
	query := `
		select id, workspace_id, key_material
		from signing_keys
		where id = ? and active = 1
	`
	args := []any{keyID}
	if scoped {
		query += " and workspace_id = ?"
		args = append(args, workspaceID)
	}
	var key signingKey
	err := s.DB.QueryRowContext(ctx, query, args...).Scan(&key.ID, &key.WorkspaceID, &key.Material)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return signingKey{}, ErrKeyNotFound
		}
		return signingKey{}, fmt.Errorf("load signing key: %w", err)
	}
	return key, nil
}

func validateReference(reference string) error {
	if reference == "" {
		return fmt.Errorf("%w: reference is required", ErrInvalidInput)
	}
	if len(reference) > maxReferenceSize {
		return fmt.Errorf("%w: reference exceeds 512 bytes", ErrInvalidInput)
	}
	return nil
}
