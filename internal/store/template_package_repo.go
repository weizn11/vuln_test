package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const templatePackageColumns = `id, workspace_id, name, manifest_json, storage_key, status, created_by, created_at, updated_at, published_at`

func CreateTemplatePackage(db *sql.DB, item domain.TemplatePackage) error {
	return createTemplatePackage(db, item)
}

func CreateTemplatePackageTx(tx *sql.Tx, item domain.TemplatePackage) error {
	return createTemplatePackage(tx, item)
}

func createTemplatePackage(db sqlExecutor, item domain.TemplatePackage) error {
	if item.Status == "" {
		item.Status = "draft"
	}
	if item.CreatedAt == "" {
		item.CreatedAt = nowRFC3339()
	}
	if item.UpdatedAt == "" {
		item.UpdatedAt = item.CreatedAt
	}
	_, err := db.Exec(`insert into template_packages (`+templatePackageColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.Name, encodeJSON(item.Manifest), item.StorageKey, item.Status, item.CreatedBy, item.CreatedAt, item.UpdatedAt, item.PublishedAt)
	return err
}

func GetTemplatePackage(db *sql.DB, packageID string) (domain.TemplatePackage, error) {
	return scanTemplatePackage(db.QueryRow(`select `+templatePackageColumns+` from template_packages where id = ?`, packageID))
}

func GetTemplatePackageForWorkspace(db *sql.DB, workspaceID, packageID string) (domain.TemplatePackage, error) {
	return scanTemplatePackage(db.QueryRow(`select `+templatePackageColumns+` from template_packages where workspace_id = ? and id = ?`, workspaceID, packageID))
}

func ListTemplatePackages(db *sql.DB, workspaceID string) ([]domain.TemplatePackage, error) {
	rows, err := db.Query(`select `+templatePackageColumns+` from template_packages where workspace_id = ? order by name asc, id asc`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.TemplatePackage
	for rows.Next() {
		item, err := scanTemplatePackage(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func UpdateTemplatePackage(db *sql.DB, item domain.TemplatePackage) error {
	if item.UpdatedAt == "" {
		item.UpdatedAt = nowRFC3339()
	}
	_, err := db.Exec(`update template_packages set name = ?, manifest_json = ?, storage_key = ?, status = ?, updated_at = ?, published_at = ? where workspace_id = ? and id = ?`,
		item.Name, encodeJSON(item.Manifest), item.StorageKey, item.Status, item.UpdatedAt, item.PublishedAt, item.WorkspaceID, item.ID)
	return err
}

func UpdateTemplatePackageStatus(db *sql.DB, packageID, status, publishedAt string) error {
	updatedAt := nowRFC3339()
	_, err := db.Exec(`update template_packages set status = ?, published_at = ?, updated_at = ? where id = ?`, status, publishedAt, updatedAt, packageID)
	return err
}

func scanTemplatePackage(row rowScanner) (domain.TemplatePackage, error) {
	var item domain.TemplatePackage
	var manifestJSON string
	if err := row.Scan(&item.ID, &item.WorkspaceID, &item.Name, &manifestJSON, &item.StorageKey, &item.Status, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt, &item.PublishedAt); err != nil {
		return item, err
	}
	item.Manifest = jsonMap(manifestJSON)
	return item, nil
}
