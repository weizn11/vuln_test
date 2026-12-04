package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const templateAssetColumns = `id, workspace_id, template_id, alias, source_ref, asset_kind, version, created_by, created_at, updated_at`

func CreateTemplateAsset(db *sql.DB, item domain.TemplateAsset) error {
	if item.AssetKind == "" {
		item.AssetKind = "partial"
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
	_, err := db.Exec(`insert into template_assets (`+templateAssetColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.TemplateID, item.Alias, item.SourceRef, item.AssetKind, item.Version, item.CreatedBy, item.CreatedAt, item.UpdatedAt)
	return err
}

func UpdateTemplateAsset(db *sql.DB, item domain.TemplateAsset) error {
	if item.UpdatedAt == "" {
		item.UpdatedAt = nowRFC3339()
	}
	_, err := db.Exec(`update template_assets set alias = ?, source_ref = ?, asset_kind = ?, version = version + 1, updated_at = ? where workspace_id = ? and id = ?`,
		item.Alias, item.SourceRef, item.AssetKind, item.UpdatedAt, item.WorkspaceID, item.ID)
	return err
}

func GetTemplateAsset(db *sql.DB, templateID, alias string) (domain.TemplateAsset, error) {
	return scanTemplateAsset(db.QueryRow(`select `+templateAssetColumns+` from template_assets where template_id = ? and alias = ?`, templateID, alias))
}

func GetTemplateAssetByID(db *sql.DB, assetID string) (domain.TemplateAsset, error) {
	return scanTemplateAsset(db.QueryRow(`select `+templateAssetColumns+` from template_assets where id = ?`, assetID))
}

func GetTemplateAssetForWorkspace(db *sql.DB, workspaceID, assetID string) (domain.TemplateAsset, error) {
	return scanTemplateAsset(db.QueryRow(`select `+templateAssetColumns+` from template_assets where workspace_id = ? and id = ?`, workspaceID, assetID))
}

func ListTemplateAssets(db *sql.DB, templateID string) ([]domain.TemplateAsset, error) {
	rows, err := db.Query(`select `+templateAssetColumns+` from template_assets where template_id = ? order by alias asc, id asc`, templateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.TemplateAsset
	for rows.Next() {
		item, err := scanTemplateAsset(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanTemplateAsset(row rowScanner) (domain.TemplateAsset, error) {
	var item domain.TemplateAsset
	err := row.Scan(&item.ID, &item.WorkspaceID, &item.TemplateID, &item.Alias, &item.SourceRef, &item.AssetKind, &item.Version, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}
