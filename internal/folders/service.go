package folders

import (
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

const (
	MaxNameLength = 160
	MaxSlugLength = 64
)

var (
	ErrNotFound      = errors.New("folder workspace not found")
	ErrInvalidName   = errors.New("folder name must contain between 1 and 160 characters")
	ErrInvalidSlug   = errors.New("folder slug must contain 1 to 64 lowercase letters, digits, or hyphens")
	ErrInvalidParent = errors.New("parent folder must belong to the same workspace")
	ErrConflict      = errors.New("a folder with this slug already exists under the parent")
)

var slugPattern = regexp.MustCompile(`^[a-z0-9-]+$`)

// Folder is a named node in a workspace folder tree.
type Folder struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	ParentID    string `json:"parent_id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	CreatedBy   string `json:"created_by"`
	CreatedAt   string `json:"created_at"`
}

// Service manages workspace folders.
type Service struct {
	DB *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{DB: db}
}

// Create adds a root folder or a child of a folder in the same workspace.
func (s *Service) Create(workspaceSlug, createdBy, name, slug, parentID string) (Folder, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > MaxNameLength {
		return Folder{}, ErrInvalidName
	}
	if len(slug) == 0 || len(slug) > MaxSlugLength || !slugPattern.MatchString(slug) {
		return Folder{}, ErrInvalidSlug
	}
	workspace, err := store.WorkspaceBySlug(s.DB, workspaceSlug)
	if errors.Is(err, sql.ErrNoRows) {
		return Folder{}, ErrNotFound
	}
	if err != nil {
		return Folder{}, err
	}
	if parentID != "" {
		var exists int
		err := s.DB.QueryRow(`select 1 from folders where id = ? and workspace_id = ?`, parentID, workspace.ID).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return Folder{}, ErrInvalidParent
		}
		if err != nil {
			return Folder{}, err
		}
	}
	item := Folder{
		ID:          "folder-" + uuid.NewString(),
		WorkspaceID: workspace.ID,
		ParentID:    parentID,
		Name:        name,
		Slug:        slug,
		CreatedBy:   createdBy,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	result, err := s.DB.Exec(`
		insert into folders (id, workspace_id, parent_id, name, slug, created_by, created_at)
		values (?, ?, ?, ?, ?, ?, ?)
		on conflict(workspace_id, parent_id, slug) do nothing
	`, item.ID, item.WorkspaceID, item.ParentID, item.Name, item.Slug, item.CreatedBy, item.CreatedAt)
	if err != nil {
		return Folder{}, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return Folder{}, err
	}
	if count != 1 {
		return Folder{}, ErrConflict
	}
	return item, nil
}

// List returns all folders in a workspace ordered by name.
func (s *Service) List(workspaceSlug string) ([]Folder, error) {
	workspace, err := store.WorkspaceBySlug(s.DB, workspaceSlug)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(`
		select id, workspace_id, parent_id, name, slug, created_by, created_at
		from folders
		where workspace_id = ?
		order by name asc, id asc
	`, workspace.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Folder, 0)
	for rows.Next() {
		var item Folder
		if err := rows.Scan(&item.ID, &item.WorkspaceID, &item.ParentID, &item.Name, &item.Slug, &item.CreatedBy, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
