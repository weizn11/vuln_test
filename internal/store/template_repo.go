package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const templateColumns = `id, workspace_id, name, engine, entrypoint, partial_ref, content, preview_source, created_by, kind, parent_id, status, version, created_at, updated_at`

func CreateTemplate(db *sql.DB, item domain.Template) error {
	if item.Kind == "" {
		item.Kind = "document"
	}
	if item.Status == "" {
		item.Status = "active"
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
	_, err := db.Exec(`insert into templates (`+templateColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.Name, item.Engine, item.Entrypoint, item.PartialRef, item.Content, item.PreviewSource, item.CreatedBy, item.Kind, item.ParentID, item.Status, item.Version, item.CreatedAt, item.UpdatedAt)
	return err
}

func UpdateTemplate(db *sql.DB, item domain.Template) error {
	if item.UpdatedAt == "" {
		item.UpdatedAt = nowRFC3339()
	}
	_, err := db.Exec(`update templates set name = ?, engine = ?, entrypoint = ?, partial_ref = ?, content = ?, preview_source = ?, kind = ?, parent_id = ?, status = ?, version = version + 1, updated_at = ? where workspace_id = ? and id = ?`,
		item.Name, item.Engine, item.Entrypoint, item.PartialRef, item.Content, item.PreviewSource, item.Kind, item.ParentID, item.Status, item.UpdatedAt, item.WorkspaceID, item.ID)
	return err
}

func UpdateTemplatePartialRef(db *sql.DB, workspaceID, templateID, partialRef, updatedAt string) error {
	if updatedAt == "" {
		updatedAt = nowRFC3339()
	}
	_, err := db.Exec(`update templates set partial_ref = ?, version = version + 1, updated_at = ? where workspace_id = ? and id = ?`, partialRef, updatedAt, workspaceID, templateID)
	return err
}

func GetTemplate(db *sql.DB, workspaceSlug, templateID string) (domain.Template, error) {
	return scanTemplate(db.QueryRow(`
		select t.id, t.workspace_id, t.name, t.engine, t.entrypoint, t.partial_ref, t.content, t.preview_source, t.created_by, t.kind, t.parent_id, t.status, t.version, t.created_at, t.updated_at
		from templates t
		join workspaces w on w.id = t.workspace_id
		where w.slug = ? and t.id = ?
	`, workspaceSlug, templateID))
}

func GetTemplateByID(db *sql.DB, templateID string) (domain.Template, error) {
	return scanTemplate(db.QueryRow(`select `+templateColumns+` from templates where id = ?`, templateID))
}

func GetTemplateForWorkspace(db *sql.DB, workspaceID, templateID string) (domain.Template, error) {
	return scanTemplate(db.QueryRow(`select `+templateColumns+` from templates where workspace_id = ? and id = ?`, workspaceID, templateID))
}

func ListTemplates(db *sql.DB, workspaceID string) ([]domain.Template, error) {
	rows, err := db.Query(`select `+templateColumns+` from templates where workspace_id = ? order by name asc, id asc`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.Template
	for rows.Next() {
		item, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanTemplate(row rowScanner) (domain.Template, error) {
	var item domain.Template
	err := row.Scan(&item.ID, &item.WorkspaceID, &item.Name, &item.Engine, &item.Entrypoint, &item.PartialRef, &item.Content, &item.PreviewSource, &item.CreatedBy, &item.Kind, &item.ParentID, &item.Status, &item.Version, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}
