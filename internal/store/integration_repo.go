package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const integrationColumns = `id, workspace_id, kind, display_name, target_url, allow_origin, secret_ref, shared_secret, probe_mode, schedule_json, status, created_at, updated_at`

func CreateIntegration(db *sql.DB, item domain.IntegrationEndpoint) error {
	return createIntegration(db, item)
}

func CreateIntegrationTx(tx *sql.Tx, item domain.IntegrationEndpoint) error {
	return createIntegration(tx, item)
}

func createIntegration(db sqlExecutor, item domain.IntegrationEndpoint) error {
	if item.ProbeMode == "" {
		item.ProbeMode = "summary"
	}
	if item.Status == "" {
		item.Status = "active"
	}
	if item.CreatedAt == "" {
		item.CreatedAt = nowRFC3339()
	}
	if item.UpdatedAt == "" {
		item.UpdatedAt = item.CreatedAt
	}
	_, err := db.Exec(`insert into integrations (`+integrationColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.Kind, item.DisplayName, item.TargetURL, item.AllowOrigin, item.SecretRef, item.SharedSecret, item.ProbeMode, encodeJSON(item.Schedule), item.Status, item.CreatedAt, item.UpdatedAt)
	return err
}

func UpdateIntegration(db *sql.DB, item domain.IntegrationEndpoint) error {
	if item.UpdatedAt == "" {
		item.UpdatedAt = nowRFC3339()
	}
	_, err := db.Exec(`update integrations set kind = ?, display_name = ?, target_url = ?, allow_origin = ?, secret_ref = ?, shared_secret = ?, probe_mode = ?, schedule_json = ?, status = ?, updated_at = ? where workspace_id = ? and id = ?`,
		item.Kind, item.DisplayName, item.TargetURL, item.AllowOrigin, item.SecretRef, item.SharedSecret, item.ProbeMode, encodeJSON(item.Schedule), item.Status, item.UpdatedAt, item.WorkspaceID, item.ID)
	return err
}

func GetIntegrationForWorkspace(db *sql.DB, workspaceSlug string) (domain.IntegrationEndpoint, error) {
	return scanIntegration(db.QueryRow(`
		select i.id, i.workspace_id, i.kind, i.display_name, i.target_url, i.allow_origin, i.secret_ref, i.shared_secret, i.probe_mode, i.schedule_json, i.status, i.created_at, i.updated_at
		from integrations i
		join workspaces w on w.id = i.workspace_id
		where w.slug = ?
		order by i.display_name asc limit 1
	`, workspaceSlug))
}

func GetIntegrationByID(db *sql.DB, integrationID string) (domain.IntegrationEndpoint, error) {
	return scanIntegration(db.QueryRow(`select `+integrationColumns+` from integrations where id = ?`, integrationID))
}

func GetIntegrationInWorkspace(db *sql.DB, workspaceID, integrationID string) (domain.IntegrationEndpoint, error) {
	return scanIntegration(db.QueryRow(`select `+integrationColumns+` from integrations where workspace_id = ? and id = ?`, workspaceID, integrationID))
}

func ListIntegrations(db *sql.DB, workspaceID string) ([]domain.IntegrationEndpoint, error) {
	rows, err := db.Query(`select `+integrationColumns+` from integrations where workspace_id = ? order by display_name asc, id asc`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.IntegrationEndpoint
	for rows.Next() {
		item, err := scanIntegration(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanIntegration(row rowScanner) (domain.IntegrationEndpoint, error) {
	var item domain.IntegrationEndpoint
	var scheduleJSON string
	if err := row.Scan(&item.ID, &item.WorkspaceID, &item.Kind, &item.DisplayName, &item.TargetURL, &item.AllowOrigin, &item.SecretRef, &item.SharedSecret, &item.ProbeMode, &scheduleJSON, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return item, err
	}
	item.Schedule = jsonMap(scheduleJSON)
	return item, nil
}
