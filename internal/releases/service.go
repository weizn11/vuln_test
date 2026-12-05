package releases

import (
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	StatusDraft    = "draft"
	StatusReview   = "review"
	StatusApproved = "approved"

	PublicationKindLive     = "live"
	PublicationKindSnapshot = "snapshot"
)

var (
	ErrNotFound         = errors.New("release resource not found")
	ErrInvalidState     = errors.New("release request state does not allow this operation")
	ErrNotRequester     = errors.New("only the requester can submit the release request")
	ErrSelfApproval     = errors.New("requester cannot approve the release request")
	ErrDocumentMismatch = errors.New("release request document does not match the target document")
	ErrVersionMismatch  = errors.New("release request version does not match the current document version")
	ErrConflict         = errors.New("publication already exists for this document version")
)

// ReleaseRequest is an approval request for a document version.
type ReleaseRequest struct {
	ID              string `json:"id"`
	WorkspaceID     string `json:"workspace_id"`
	DocumentID      string `json:"document_id"`
	DocumentVersion int    `json:"document_version"`
	RequestedBy     string `json:"requested_by"`
	Status          string `json:"status"`
	SubmittedAt     string `json:"submitted_at"`
	ApprovedBy      string `json:"approved_by"`
	ApprovedAt      string `json:"approved_at"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

// Publication records a document publication made through an approval.
type Publication struct {
	ID            string `json:"id"`
	WorkspaceID   string `json:"workspace_id"`
	DocumentID    string `json:"document_id"`
	ApprovalID    string `json:"approval_id"`
	Kind          string `json:"kind"`
	SourceVersion int    `json:"source_version"`
	PublishedBy   string `json:"published_by"`
	CreatedAt     string `json:"created_at"`
}

// Service manages document approvals and publications.
type Service struct {
	DB *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{DB: db}
}

// Create creates a draft approval for the current document version.
func (s *Service) Create(workspaceSlug, documentID, memberID string) (ReleaseRequest, error) {
	document, err := findDocument(s.DB, workspaceSlug, documentID)
	if err != nil {
		return ReleaseRequest{}, err
	}
	now := nowRFC3339()
	item := ReleaseRequest{
		ID:              "rel-" + uuid.NewString(),
		WorkspaceID:     document.WorkspaceID,
		DocumentID:      document.ID,
		DocumentVersion: document.Version,
		RequestedBy:     memberID,
		Status:          StatusDraft,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	_, err = s.DB.Exec(`
		insert into release_requests (
			id, workspace_id, document_id, document_version, requested_by, status,
			submitted_at, approved_by, approved_at, created_at, updated_at
		) values (?, ?, ?, ?, ?, ?, '', '', '', ?, ?)
	`, item.ID, item.WorkspaceID, item.DocumentID, item.DocumentVersion, item.RequestedBy, item.Status, item.CreatedAt, item.UpdatedAt)
	if err != nil {
		return ReleaseRequest{}, err
	}
	return item, nil
}

// Get returns an approval from the specified workspace.
func (s *Service) Get(workspaceSlug, requestID string) (ReleaseRequest, error) {
	return findReleaseRequest(s.DB, workspaceSlug, requestID)
}

// Submit moves a draft approval to review on behalf of its requester.
func (s *Service) Submit(workspaceSlug, requestID, memberID string) (ReleaseRequest, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return ReleaseRequest{}, err
	}
	defer tx.Rollback()

	item, err := findReleaseRequest(tx, workspaceSlug, requestID)
	if err != nil {
		return ReleaseRequest{}, err
	}
	if item.RequestedBy != memberID {
		return ReleaseRequest{}, ErrNotRequester
	}
	if item.Status != StatusDraft {
		return ReleaseRequest{}, ErrInvalidState
	}
	now := nowRFC3339()
	result, err := tx.Exec(`
		update release_requests
		set status = ?, submitted_at = ?, updated_at = ?
		where id = ? and workspace_id = ? and requested_by = ? and status = ?
	`, StatusReview, now, now, item.ID, item.WorkspaceID, memberID, StatusDraft)
	if err != nil {
		return ReleaseRequest{}, err
	}
	if err := requireOneRow(result, ErrInvalidState); err != nil {
		return ReleaseRequest{}, err
	}
	item.Status = StatusReview
	item.SubmittedAt = now
	item.UpdatedAt = now
	if err := tx.Commit(); err != nil {
		return ReleaseRequest{}, err
	}
	return item, nil
}

// Approve moves a review approval to approved using a different member.
func (s *Service) Approve(workspaceSlug, requestID, memberID string) (ReleaseRequest, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return ReleaseRequest{}, err
	}
	defer tx.Rollback()

	item, err := findReleaseRequest(tx, workspaceSlug, requestID)
	if err != nil {
		return ReleaseRequest{}, err
	}
	if item.RequestedBy == memberID {
		return ReleaseRequest{}, ErrSelfApproval
	}
	if item.Status != StatusReview {
		return ReleaseRequest{}, ErrInvalidState
	}
	now := nowRFC3339()
	result, err := tx.Exec(`
		update release_requests
		set status = ?, approved_by = ?, approved_at = ?, updated_at = ?
		where id = ? and workspace_id = ? and requested_by <> ? and status = ?
	`, StatusApproved, memberID, now, now, item.ID, item.WorkspaceID, memberID, StatusReview)
	if err != nil {
		return ReleaseRequest{}, err
	}
	if err := requireOneRow(result, ErrInvalidState); err != nil {
		return ReleaseRequest{}, err
	}
	item.Status = StatusApproved
	item.ApprovedBy = memberID
	item.ApprovedAt = now
	item.UpdatedAt = now
	if err := tx.Commit(); err != nil {
		return ReleaseRequest{}, err
	}
	return item, nil
}

// Publish records a live publication for the current document version.
func (s *Service) Publish(workspaceSlug, documentID, approvalID, memberID string) (Publication, error) {
	return s.publish(workspaceSlug, documentID, approvalID, memberID, PublicationKindLive, false)
}

// PublishVersion records a snapshot after validating its document and version.
func (s *Service) PublishVersion(workspaceSlug, documentID, approvalID, memberID string) (Publication, error) {
	return s.publish(workspaceSlug, documentID, approvalID, memberID, PublicationKindSnapshot, true)
}

func (s *Service) publish(workspaceSlug, documentID, approvalID, memberID, kind string, matchVersion bool) (Publication, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return Publication{}, err
	}
	defer tx.Rollback()

	document, err := findDocument(tx, workspaceSlug, documentID)
	if err != nil {
		return Publication{}, err
	}
	approval, err := findReleaseRequest(tx, workspaceSlug, approvalID)
	if err != nil {
		return Publication{}, err
	}
	if approval.Status != StatusApproved {
		return Publication{}, ErrInvalidState
	}
	if matchVersion {
		if approval.DocumentID != document.ID {
			return Publication{}, ErrDocumentMismatch
		}
		if approval.DocumentVersion != document.Version {
			return Publication{}, ErrVersionMismatch
		}
	}

	item := Publication{
		ID:            "pub-" + uuid.NewString(),
		WorkspaceID:   document.WorkspaceID,
		DocumentID:    document.ID,
		ApprovalID:    approval.ID,
		Kind:          kind,
		SourceVersion: document.Version,
		PublishedBy:   memberID,
		CreatedAt:     nowRFC3339(),
	}
	result, err := tx.Exec(`
		insert into publications (
			id, workspace_id, document_id, approval_id, kind, source_version, published_by, created_at
		)
		select ?, ?, ?, ?, ?, ?, ?, ?
		where not exists (
			select 1 from publications
			where workspace_id = ? and document_id = ? and kind = ? and source_version = ?
		)
	`, item.ID, item.WorkspaceID, item.DocumentID, item.ApprovalID, item.Kind, item.SourceVersion, item.PublishedBy, item.CreatedAt,
		item.WorkspaceID, item.DocumentID, item.Kind, item.SourceVersion)
	if err != nil {
		return Publication{}, err
	}
	if err := requireOneRow(result, ErrConflict); err != nil {
		return Publication{}, err
	}
	result, err = tx.Exec(`
		update documents set status = 'published', updated_at = ?
		where workspace_id = ? and id = ? and version = ?
	`, item.CreatedAt, item.WorkspaceID, item.DocumentID, item.SourceVersion)
	if err != nil {
		return Publication{}, err
	}
	if err := requireOneRow(result, ErrConflict); err != nil {
		return Publication{}, err
	}
	if err := tx.Commit(); err != nil {
		return Publication{}, err
	}
	return item, nil
}

type queryRower interface {
	QueryRow(query string, args ...any) *sql.Row
}

type document struct {
	ID          string
	WorkspaceID string
	Version     int
}

func findDocument(q queryRower, workspaceSlug, documentID string) (document, error) {
	var item document
	err := q.QueryRow(`
		select d.id, d.workspace_id, d.version
		from documents d
		join workspaces w on w.id = d.workspace_id
		where w.slug = ? and d.id = ?
	`, workspaceSlug, documentID).Scan(&item.ID, &item.WorkspaceID, &item.Version)
	if errors.Is(err, sql.ErrNoRows) {
		return document{}, ErrNotFound
	}
	return item, err
}

func findReleaseRequest(q queryRower, workspaceSlug, requestID string) (ReleaseRequest, error) {
	var item ReleaseRequest
	err := q.QueryRow(`
		select r.id, r.workspace_id, r.document_id, r.document_version, r.requested_by,
			r.status, r.submitted_at, r.approved_by, r.approved_at, r.created_at, r.updated_at
		from release_requests r
		join workspaces w on w.id = r.workspace_id
		where w.slug = ? and r.id = ?
	`, workspaceSlug, requestID).Scan(
		&item.ID, &item.WorkspaceID, &item.DocumentID, &item.DocumentVersion, &item.RequestedBy,
		&item.Status, &item.SubmittedAt, &item.ApprovedBy, &item.ApprovedAt, &item.CreatedAt, &item.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return ReleaseRequest{}, ErrNotFound
	}
	return item, err
}

func requireOneRow(result sql.Result, errNoTransition error) error {
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errNoTransition
	}
	return nil
}

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}
