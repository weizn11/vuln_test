package comments

import (
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

const (
	StatusOpen     = "open"
	StatusResolved = "resolved"
	MaxBodyLength  = 4000
)

var (
	ErrNotFound        = errors.New("comment resource not found")
	ErrInvalidBody     = errors.New("comment body must contain between 1 and 4000 characters")
	ErrInvalidParent   = errors.New("parent comment must be open and belong to the same document")
	ErrAlreadyResolved = errors.New("comment is already resolved")
)

// Comment is a discussion entry attached to a document.
type Comment struct {
	ID                 string `json:"id"`
	WorkspaceID        string `json:"workspace_id"`
	DocumentID         string `json:"document_id"`
	ParentID           string `json:"parent_id"`
	AuthorMembershipID string `json:"author_membership_id"`
	Body               string `json:"body"`
	Status             string `json:"status"`
	CreatedAt          string `json:"created_at"`
}

// Service manages document comments.
type Service struct {
	DB *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{DB: db}
}

// Create adds an open comment, optionally as a reply to an open comment on the same document.
func (s *Service) Create(workspaceSlug, documentID, authorMembershipID, body, parentID string) (Comment, error) {
	body = strings.TrimSpace(body)
	if body == "" || utf8.RuneCountInString(body) > MaxBodyLength {
		return Comment{}, ErrInvalidBody
	}
	document, err := store.GetDocument(s.DB, workspaceSlug, documentID)
	if errors.Is(err, sql.ErrNoRows) {
		return Comment{}, ErrNotFound
	}
	if err != nil {
		return Comment{}, err
	}
	if parentID != "" {
		var exists int
		err := s.DB.QueryRow(`
			select 1 from comments
			where id = ? and workspace_id = ? and document_id = ? and status = ?
		`, parentID, document.WorkspaceID, document.ID, StatusOpen).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return Comment{}, ErrInvalidParent
		}
		if err != nil {
			return Comment{}, err
		}
	}
	item := Comment{
		ID:                 "comment-" + uuid.NewString(),
		WorkspaceID:        document.WorkspaceID,
		DocumentID:         document.ID,
		ParentID:           parentID,
		AuthorMembershipID: authorMembershipID,
		Body:               body,
		Status:             StatusOpen,
		CreatedAt:          time.Now().UTC().Format(time.RFC3339),
	}
	_, err = s.DB.Exec(`
		insert into comments (
			id, workspace_id, document_id, parent_id, author_membership_id, body, status, created_at
		) values (?, ?, ?, ?, ?, ?, ?, ?)
	`, item.ID, item.WorkspaceID, item.DocumentID, item.ParentID, item.AuthorMembershipID, item.Body, item.Status, item.CreatedAt)
	if err != nil {
		return Comment{}, err
	}
	return item, nil
}

// List returns every comment on a document in chronological order.
func (s *Service) List(workspaceSlug, documentID string) ([]Comment, error) {
	document, err := store.GetDocument(s.DB, workspaceSlug, documentID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(`
		select id, workspace_id, document_id, parent_id, author_membership_id, body, status, created_at
		from comments
		where workspace_id = ? and document_id = ?
		order by created_at asc, id asc
	`, document.WorkspaceID, document.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Comment, 0)
	for rows.Next() {
		item, err := scanComment(rows)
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

// Resolve marks an open comment in the workspace as resolved.
func (s *Service) Resolve(workspaceSlug, commentID string) (Comment, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return Comment{}, err
	}
	defer tx.Rollback()
	item, err := findComment(tx, workspaceSlug, commentID)
	if err != nil {
		return Comment{}, err
	}
	if item.Status != StatusOpen {
		return Comment{}, ErrAlreadyResolved
	}
	result, err := tx.Exec(`
		update comments set status = ?
		where id = ? and workspace_id = ? and status = ?
	`, StatusResolved, item.ID, item.WorkspaceID, StatusOpen)
	if err != nil {
		return Comment{}, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return Comment{}, err
	}
	if count != 1 {
		return Comment{}, ErrAlreadyResolved
	}
	if err := tx.Commit(); err != nil {
		return Comment{}, err
	}
	item.Status = StatusResolved
	return item, nil
}

type queryRower interface {
	QueryRow(query string, args ...any) *sql.Row
}

func findComment(q queryRower, workspaceSlug, commentID string) (Comment, error) {
	item, err := scanComment(q.QueryRow(`
		select c.id, c.workspace_id, c.document_id, c.parent_id, c.author_membership_id, c.body, c.status, c.created_at
		from comments c
		join documents d on d.id = c.document_id and d.workspace_id = c.workspace_id
		join workspaces w on w.id = c.workspace_id
		where w.slug = ? and c.id = ?
	`, workspaceSlug, commentID))
	if errors.Is(err, sql.ErrNoRows) {
		return Comment{}, ErrNotFound
	}
	return item, err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanComment(row rowScanner) (Comment, error) {
	var item Comment
	err := row.Scan(
		&item.ID, &item.WorkspaceID, &item.DocumentID, &item.ParentID,
		&item.AuthorMembershipID, &item.Body, &item.Status, &item.CreatedAt,
	)
	return item, err
}
