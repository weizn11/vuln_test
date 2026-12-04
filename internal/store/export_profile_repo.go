package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const exportProfileColumns = `id, workspace_id, name, format, parent_id, command_template, settings_json, status, created_at, updated_at`

func CreateExportProfile(db *sql.DB, item domain.ExportProfile) error {
	if item.Status == "" {
		item.Status = "active"
	}
	if item.CreatedAt == "" {
		item.CreatedAt = nowRFC3339()
	}
	if item.UpdatedAt == "" {
		item.UpdatedAt = item.CreatedAt
	}
	_, err := db.Exec(`insert into export_profiles (`+exportProfileColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.Name, item.Format, item.ParentID, item.CommandTemplate, encodeJSON(item.Settings), item.Status, item.CreatedAt, item.UpdatedAt)
	return err
}

func GetExportProfile(db *sql.DB, profileID string) (domain.ExportProfile, error) {
	return scanExportProfile(db.QueryRow(`select `+exportProfileColumns+` from export_profiles where id = ?`, profileID))
}

func GetExportProfileForWorkspace(db *sql.DB, workspaceID, profileID string) (domain.ExportProfile, error) {
	return scanExportProfile(db.QueryRow(`select `+exportProfileColumns+` from export_profiles where workspace_id = ? and id = ?`, workspaceID, profileID))
}

func ListExportProfiles(db *sql.DB, workspaceID string) ([]domain.ExportProfile, error) {
	rows, err := db.Query(`select `+exportProfileColumns+` from export_profiles where workspace_id = ? order by name asc, id asc`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.ExportProfile
	for rows.Next() {
		item, err := scanExportProfile(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func UpdateExportProfile(db *sql.DB, item domain.ExportProfile) error {
	if item.UpdatedAt == "" {
		item.UpdatedAt = nowRFC3339()
	}
	_, err := db.Exec(`update export_profiles set name = ?, format = ?, parent_id = ?, command_template = ?, settings_json = ?, status = ?, updated_at = ? where workspace_id = ? and id = ?`,
		item.Name, item.Format, item.ParentID, item.CommandTemplate, encodeJSON(item.Settings), item.Status, item.UpdatedAt, item.WorkspaceID, item.ID)
	return err
}

func scanExportProfile(row rowScanner) (domain.ExportProfile, error) {
	var item domain.ExportProfile
	var settingsJSON string
	if err := row.Scan(&item.ID, &item.WorkspaceID, &item.Name, &item.Format, &item.ParentID, &item.CommandTemplate, &settingsJSON, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return item, err
	}
	item.Settings = jsonMap(settingsJSON)
	return item, nil
}
