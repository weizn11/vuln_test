package store

import (
	"database/sql"

	"github.com/wayne/vuln_test/internal/domain"
)

func GetIntegrationForWorkspace(db *sql.DB, workspaceSlug string) (domain.IntegrationEndpoint, error) {
	var item domain.IntegrationEndpoint
	err := db.QueryRow(`
		select i.id, i.workspace_id, i.kind, i.display_name, i.target_url, i.shared_secret, i.status
		from integrations i
		join workspaces w on w.id = i.workspace_id
		where w.slug = ?
		order by i.display_name asc limit 1
	`, workspaceSlug).Scan(&item.ID, &item.WorkspaceID, &item.Kind, &item.DisplayName, &item.TargetURL, &item.SharedSecret, &item.Status)
	return item, err
}

func CreateProbeRun(db *sql.DB, item domain.ProbeRun) error {
	_, err := db.Exec(`insert into probe_runs (id, integration_id, workspace_id, requested_by, probe_mode, target_url, result_summary, evidence_key, status) values (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.IntegrationID, item.WorkspaceID, item.RequestedBy, item.ProbeMode, item.TargetURL, item.ResultSummary, item.EvidenceKey, item.Status)
	return err
}

func GetProbeRun(db *sql.DB, probeID string) (domain.ProbeRun, error) {
	var item domain.ProbeRun
	err := db.QueryRow(`select id, integration_id, workspace_id, requested_by, probe_mode, target_url, result_summary, evidence_key, status from probe_runs where id = ?`, probeID).
		Scan(&item.ID, &item.IntegrationID, &item.WorkspaceID, &item.RequestedBy, &item.ProbeMode, &item.TargetURL, &item.ResultSummary, &item.EvidenceKey, &item.Status)
	return item, err
}
