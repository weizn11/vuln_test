package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const exportJobColumns = `id, workspace_id, document_id, requested_by, format, profile_name, profile_id, output_name, source_job_id, share_grant_id, parameter_blob, status, result_key, created_at, updated_at, finished_at, error_message`

func CreateExportJob(db *sql.DB, item domain.ExportJob) error {
	return createExportJob(db, item)
}

func CreateExportJobTx(tx *sql.Tx, item domain.ExportJob) error {
	return createExportJob(tx, item)
}

func createExportJob(db sqlExecutor, item domain.ExportJob) error {
	if item.UpdatedAt == "" {
		item.UpdatedAt = item.CreatedAt
	}
	_, err := db.Exec(`insert into export_jobs (`+exportJobColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.DocumentID, item.RequestedBy, item.Format, item.ProfileName, item.ProfileID, item.OutputName, item.SourceJobID, item.ShareGrantID, encodeJSON(item.Parameters), item.Status, item.ResultKey, item.CreatedAt, item.UpdatedAt, item.FinishedAt, item.Error)
	return err
}

func GetExportJob(db *sql.DB, jobID string) (domain.ExportJob, error) {
	return scanExportJob(db.QueryRow(`select `+exportJobColumns+` from export_jobs where id = ?`, jobID))
}

func GetExportJobForWorkspace(db *sql.DB, workspaceID, jobID string) (domain.ExportJob, error) {
	return scanExportJob(db.QueryRow(`select `+exportJobColumns+` from export_jobs where workspace_id = ? and id = ?`, workspaceID, jobID))
}

func UpdateExportJobResult(db *sql.DB, jobID, status, resultKey, finishedAt, errorMessage string) error {
	_, err := db.Exec(`update export_jobs set status = ?, result_key = ?, finished_at = ?, updated_at = ?, error_message = ? where id = ?`,
		status, resultKey, finishedAt, finishedAt, errorMessage, jobID)
	return err
}

func CreateExportArtifact(db *sql.DB, item domain.ExportArtifact) error {
	_, err := db.Exec(`insert into export_artifacts (id, job_id, workspace_id, storage_key, download_token, content_type, created_at) values (?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.JobID, item.WorkspaceID, item.StorageKey, item.DownloadToken, item.ContentType, item.CreatedAt)
	return err
}

func GetExportArtifactByJob(db *sql.DB, jobID string) (domain.ExportArtifact, error) {
	var item domain.ExportArtifact
	err := db.QueryRow(`select id, job_id, workspace_id, storage_key, download_token, content_type, created_at from export_artifacts where job_id = ? order by created_at desc limit 1`, jobID).
		Scan(&item.ID, &item.JobID, &item.WorkspaceID, &item.StorageKey, &item.DownloadToken, &item.ContentType, &item.CreatedAt)
	return item, err
}

func scanExportJob(row rowScanner) (domain.ExportJob, error) {
	var item domain.ExportJob
	var paramJSON string
	if err := row.Scan(&item.ID, &item.WorkspaceID, &item.DocumentID, &item.RequestedBy, &item.Format, &item.ProfileName, &item.ProfileID, &item.OutputName, &item.SourceJobID, &item.ShareGrantID, &paramJSON, &item.Status, &item.ResultKey, &item.CreatedAt, &item.UpdatedAt, &item.FinishedAt, &item.Error); err != nil {
		return item, err
	}
	item.Parameters = jsonMap(paramJSON)
	return item, nil
}
