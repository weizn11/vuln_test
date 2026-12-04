package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const probeRunColumns = `id, integration_id, job_id, workspace_id, requested_by, probe_mode, target_url, result_summary, evidence_key, status, response_status, created_at, started_at, finished_at`

func CreateProbeRun(db *sql.DB, item domain.ProbeRun) error {
	return createProbeRun(db, item)
}

func CreateProbeRunTx(tx *sql.Tx, item domain.ProbeRun) error {
	return createProbeRun(tx, item)
}

func createProbeRun(db sqlExecutor, item domain.ProbeRun) error {
	if item.ProbeMode == "" {
		item.ProbeMode = "summary"
	}
	if item.Status == "" {
		item.Status = "queued"
	}
	if item.CreatedAt == "" {
		item.CreatedAt = nowRFC3339()
	}
	_, err := db.Exec(`insert into probe_runs (`+probeRunColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.IntegrationID, item.JobID, item.WorkspaceID, item.RequestedBy, item.ProbeMode, item.TargetURL, item.ResultSummary, item.EvidenceKey, item.Status, item.ResponseStatus, item.CreatedAt, item.StartedAt, item.FinishedAt)
	return err
}

func GetProbeRun(db *sql.DB, probeID string) (domain.ProbeRun, error) {
	return scanProbeRun(db.QueryRow(`select `+probeRunColumns+` from probe_runs where id = ?`, probeID))
}

func GetProbeRunForWorkspace(db *sql.DB, workspaceID, probeID string) (domain.ProbeRun, error) {
	return scanProbeRun(db.QueryRow(`select `+probeRunColumns+` from probe_runs where workspace_id = ? and id = ?`, workspaceID, probeID))
}

func ListProbeRunsForIntegration(db *sql.DB, workspaceID, integrationID string) ([]domain.ProbeRun, error) {
	rows, err := db.Query(`select `+probeRunColumns+` from probe_runs where workspace_id = ? and integration_id = ? order by created_at desc, id asc`, workspaceID, integrationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.ProbeRun
	for rows.Next() {
		item, err := scanProbeRun(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func UpdateProbeRunResult(db *sql.DB, probeID, status, resultSummary, evidenceKey string, responseStatus int, finishedAt string) error {
	if finishedAt == "" {
		finishedAt = nowRFC3339()
	}
	_, err := db.Exec(`update probe_runs set status = ?, result_summary = ?, evidence_key = ?, response_status = ?, finished_at = ? where id = ?`,
		status, resultSummary, evidenceKey, responseStatus, finishedAt, probeID)
	return err
}

func scanProbeRun(row rowScanner) (domain.ProbeRun, error) {
	var item domain.ProbeRun
	err := row.Scan(&item.ID, &item.IntegrationID, &item.JobID, &item.WorkspaceID, &item.RequestedBy, &item.ProbeMode, &item.TargetURL, &item.ResultSummary, &item.EvidenceKey, &item.Status, &item.ResponseStatus, &item.CreatedAt, &item.StartedAt, &item.FinishedAt)
	return item, err
}
