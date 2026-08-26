package store

import (
	"database/sql"

	"github.com/wayne/vuln_test/internal/domain"
)

func GetTemplate(db *sql.DB, workspaceSlug, templateID string) (domain.Template, error) {
	var tpl domain.Template
	err := db.QueryRow(`
		select t.id, t.workspace_id, t.name, t.engine, t.entrypoint, t.partial_ref, t.preview_source, t.created_by
		from templates t
		join workspaces w on w.id = t.workspace_id
		where w.slug = ? and t.id = ?
	`, workspaceSlug, templateID).Scan(&tpl.ID, &tpl.WorkspaceID, &tpl.Name, &tpl.Engine, &tpl.Entrypoint, &tpl.PartialRef, &tpl.PreviewSource, &tpl.CreatedBy)
	return tpl, err
}
