package versions

import (
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

var (
	ErrNotFound       = errors.New("document version resource not found")
	ErrConflict       = errors.New("a snapshot already exists for this document version")
	ErrInvalidVersion = errors.New("document version must be a positive integer")
)

// DocumentVersion is an immutable snapshot of a document at a numeric version.
type DocumentVersion struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	DocumentID  string `json:"document_id"`
	Version     int    `json:"version"`
	Title       string `json:"title"`
	BodySource  string `json:"body_source"`
	Visibility  string `json:"visibility"`
	CreatedBy   string `json:"created_by"`
	CreatedAt   string `json:"created_at"`
}

// Version is an alias for DocumentVersion.
type Version = DocumentVersion

// Service captures and reads document snapshots.
type Service struct {
	DB *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{DB: db}
}

// CaptureVersion stores the document's current content without changing the document.
func (s *Service) CaptureVersion(workspaceSlug, documentID, createdBy string) (DocumentVersion, error) {
	document, err := store.GetDocument(s.DB, workspaceSlug, documentID)
	if errors.Is(err, sql.ErrNoRows) {
		return DocumentVersion{}, ErrNotFound
	}
	if err != nil {
		return DocumentVersion{}, err
	}
	item := DocumentVersion{
		ID:          "version-" + uuid.NewString(),
		WorkspaceID: document.WorkspaceID,
		DocumentID:  document.ID,
		Version:     document.Version,
		Title:       document.Title,
		BodySource:  document.BodySource,
		Visibility:  document.Visibility,
		CreatedBy:   createdBy,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	result, err := s.DB.Exec(`
		insert into document_versions (
			id, workspace_id, document_id, version, title, body_source, visibility, created_by, created_at
		) values (?, ?, ?, ?, ?, ?, ?, ?, ?)
		on conflict(document_id, version) do nothing
	`, item.ID, item.WorkspaceID, item.DocumentID, item.Version, item.Title, item.BodySource, item.Visibility, item.CreatedBy, item.CreatedAt)
	if err != nil {
		return DocumentVersion{}, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return DocumentVersion{}, err
	}
	if count != 1 {
		return DocumentVersion{}, ErrConflict
	}
	return item, nil
}

// ListVersions returns snapshots for a document ordered by numeric version.
func (s *Service) ListVersions(workspaceSlug, documentID string) ([]DocumentVersion, error) {
	document, err := store.GetDocument(s.DB, workspaceSlug, documentID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(`
		select id, workspace_id, document_id, version, title, body_source, visibility, created_by, created_at
		from document_versions
		where workspace_id = ? and document_id = ?
		order by version asc
	`, document.WorkspaceID, document.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]DocumentVersion, 0)
	for rows.Next() {
		item, err := scanVersion(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

// GetVersion returns one numeric snapshot version for a document.
func (s *Service) GetVersion(workspaceSlug, documentID string, version int) (DocumentVersion, error) {
	if version <= 0 {
		return DocumentVersion{}, ErrInvalidVersion
	}
	document, err := store.GetDocument(s.DB, workspaceSlug, documentID)
	if errors.Is(err, sql.ErrNoRows) {
		return DocumentVersion{}, ErrNotFound
	}
	if err != nil {
		return DocumentVersion{}, err
	}
	item, err := scanVersion(s.DB.QueryRow(`
		select id, workspace_id, document_id, version, title, body_source, visibility, created_by, created_at
		from document_versions
		where workspace_id = ? and document_id = ? and version = ?
	`, document.WorkspaceID, document.ID, version))
	if errors.Is(err, sql.ErrNoRows) {
		return DocumentVersion{}, ErrNotFound
	}
	return item, err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanVersion(row rowScanner) (DocumentVersion, error) {
	var item DocumentVersion
	err := row.Scan(
		&item.ID, &item.WorkspaceID, &item.DocumentID, &item.Version, &item.Title,
		&item.BodySource, &item.Visibility, &item.CreatedBy, &item.CreatedAt,
	)
	return item, err
}
