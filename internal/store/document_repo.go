package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const documentSelectColumns = `d.id, d.workspace_id, w.slug, d.slug, d.title, d.body_source, d.template_id, d.owner_membership_id, d.visibility, d.status, d.version, d.created_at, d.updated_at`

func ListWorkspacesForUser(db *sql.DB, userID string) ([]domain.Workspace, error) {
	rows, err := db.Query(`
		select w.id, w.slug, w.name, w.status, w.created_at, m.role
		from workspaces w
		join memberships m on m.workspace_id = w.id
		where m.user_id = ? and m.status = 'active'
		order by w.name asc
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.Workspace
	for rows.Next() {
		var item domain.Workspace
		if err := rows.Scan(&item.ID, &item.Slug, &item.Name, &item.Status, &item.CreatedAt, &item.Role); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func WorkspaceBySlug(db *sql.DB, slug string) (domain.Workspace, error) {
	var ws domain.Workspace
	err := db.QueryRow(`select id, slug, name, status, created_at from workspaces where slug = ?`, slug).
		Scan(&ws.ID, &ws.Slug, &ws.Name, &ws.Status, &ws.CreatedAt)
	return ws, err
}

func WorkspaceByID(db *sql.DB, workspaceID string) (domain.Workspace, error) {
	var ws domain.Workspace
	err := db.QueryRow(`select id, slug, name, status, created_at from workspaces where id = ?`, workspaceID).
		Scan(&ws.ID, &ws.Slug, &ws.Name, &ws.Status, &ws.CreatedAt)
	return ws, err
}

func CreateDocument(db *sql.DB, item domain.Document) error {
	if item.Visibility == "" {
		item.Visibility = "workspace"
	}
	if item.Status == "" {
		item.Status = "draft"
	}
	if item.Version == 0 {
		item.Version = 1
	}
	if item.CreatedAt == "" {
		item.CreatedAt = nowRFC3339()
	}
	if item.UpdatedAt == "" {
		item.UpdatedAt = item.CreatedAt
	}
	_, err := db.Exec(`insert into documents (id, workspace_id, slug, title, body_source, template_id, owner_membership_id, visibility, status, version, created_at, updated_at) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.Slug, item.Title, item.BodySource, item.TemplateID, item.OwnerMembershipID, item.Visibility, item.Status, item.Version, item.CreatedAt, item.UpdatedAt)
	return err
}

func ListDocuments(db *sql.DB, workspaceSlug string) ([]domain.Document, error) {
	rows, err := db.Query(`
		select `+documentSelectColumns+`
		from documents d
		join workspaces w on w.id = d.workspace_id
		where w.slug = ?
		order by d.title asc
	`, workspaceSlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.Document
	for rows.Next() {
		item, err := scanDocument(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func GetDocument(db *sql.DB, workspaceSlug, documentID string) (domain.Document, error) {
	return scanDocument(db.QueryRow(`
		select `+documentSelectColumns+`
		from documents d
		join workspaces w on w.id = d.workspace_id
		where w.slug = ? and d.id = ?
	`, workspaceSlug, documentID))
}

func GetDocumentByID(db *sql.DB, documentID string) (domain.Document, error) {
	return scanDocument(db.QueryRow(`
		select `+documentSelectColumns+`
		from documents d
		join workspaces w on w.id = d.workspace_id
		where d.id = ?
	`, documentID))
}

func GetDocumentForWorkspace(db *sql.DB, workspaceID, documentID string) (domain.Document, error) {
	return scanDocument(db.QueryRow(`
		select `+documentSelectColumns+`
		from documents d
		join workspaces w on w.id = d.workspace_id
		where d.workspace_id = ? and d.id = ?
	`, workspaceID, documentID))
}

func UpdateDocument(db *sql.DB, workspaceSlug, documentID, title, bodySource string) (domain.Document, error) {
	updatedAt := nowRFC3339()
	res, err := db.Exec(`update documents set title = ?, body_source = ?, version = version + 1, updated_at = ? where id = ? and workspace_id = (select id from workspaces where slug = ?)`,
		title, bodySource, updatedAt, documentID, workspaceSlug)
	if err != nil {
		return domain.Document{}, err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return domain.Document{}, sql.ErrNoRows
	}
	if err != nil {
		return domain.Document{}, err
	}
	return GetDocument(db, workspaceSlug, documentID)
}

func UpdateDocumentForWorkspace(db *sql.DB, workspaceID, documentID, title, bodySource string) (domain.Document, error) {
	updatedAt := nowRFC3339()
	res, err := db.Exec(`update documents set title = ?, body_source = ?, version = version + 1, updated_at = ? where workspace_id = ? and id = ?`,
		title, bodySource, updatedAt, workspaceID, documentID)
	if err != nil {
		return domain.Document{}, err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return domain.Document{}, sql.ErrNoRows
	}
	if err != nil {
		return domain.Document{}, err
	}
	return GetDocumentForWorkspace(db, workspaceID, documentID)
}

func scanDocument(row rowScanner) (domain.Document, error) {
	var item domain.Document
	err := row.Scan(&item.ID, &item.WorkspaceID, &item.WorkspaceSlug, &item.Slug, &item.Title, &item.BodySource, &item.TemplateID, &item.OwnerMembershipID, &item.Visibility, &item.Status, &item.Version, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}
