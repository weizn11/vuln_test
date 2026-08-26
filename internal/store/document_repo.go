package store

import (
	"database/sql"

	"github.com/wayne/vuln_test/internal/domain"
)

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

func ListDocuments(db *sql.DB, workspaceSlug string) ([]domain.Document, error) {
	rows, err := db.Query(`
		select d.id, d.workspace_id, w.slug, d.slug, d.title, d.body_source, d.template_id, d.owner_membership_id, d.visibility, d.status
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
		var item domain.Document
		if err := rows.Scan(&item.ID, &item.WorkspaceID, &item.WorkspaceSlug, &item.Slug, &item.Title, &item.BodySource, &item.TemplateID, &item.OwnerMembershipID, &item.Visibility, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func GetDocument(db *sql.DB, workspaceSlug, documentID string) (domain.Document, error) {
	var item domain.Document
	err := db.QueryRow(`
		select d.id, d.workspace_id, w.slug, d.slug, d.title, d.body_source, d.template_id, d.owner_membership_id, d.visibility, d.status
		from documents d
		join workspaces w on w.id = d.workspace_id
		where w.slug = ? and d.id = ?
	`, workspaceSlug, documentID).Scan(&item.ID, &item.WorkspaceID, &item.WorkspaceSlug, &item.Slug, &item.Title, &item.BodySource, &item.TemplateID, &item.OwnerMembershipID, &item.Visibility, &item.Status)
	return item, err
}
