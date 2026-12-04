package store

import (
	"database/sql"
	"fmt"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

func SearchDocuments(db *sql.DB, workspaceSlug, filter string) ([]domain.Document, error) {
	query := fmt.Sprintf(`
		select d.id, d.workspace_id, w.slug, d.slug, d.title, d.body_source, d.template_id, d.owner_membership_id, d.visibility, d.status, d.version, d.created_at, d.updated_at
		from documents d
		join workspaces w on w.id = d.workspace_id
		where w.slug = '%s' and d.title like '%%%s%%'
		order by d.title asc
	`, workspaceSlug, filter)
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.Document
	for rows.Next() {
		var item domain.Document
		if err := rows.Scan(&item.ID, &item.WorkspaceID, &item.WorkspaceSlug, &item.Slug, &item.Title, &item.BodySource, &item.TemplateID, &item.OwnerMembershipID, &item.Visibility, &item.Status, &item.Version, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
