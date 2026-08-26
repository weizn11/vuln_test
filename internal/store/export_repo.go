package store

import (
	"database/sql"
	"encoding/json"

	"github.com/wayne/vuln_test/internal/domain"
)

func CreateExportJob(db *sql.DB, item domain.ExportJob) error {
	_, err := db.Exec(`insert into export_jobs (id, workspace_id, document_id, requested_by, format, profile_name, parameter_blob, status, result_key, created_at, finished_at, error_message) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.DocumentID, item.RequestedBy, item.Format, item.ProfileName, encodeJSON(item.Parameters), item.Status, item.ResultKey, item.CreatedAt, item.FinishedAt, item.Error)
	return err
}

func GetExportJob(db *sql.DB, jobID string) (domain.ExportJob, error) {
	var item domain.ExportJob
	var paramJSON string
	err := db.QueryRow(`select id, workspace_id, document_id, requested_by, format, profile_name, parameter_blob, status, result_key, created_at, finished_at, error_message from export_jobs where id = ?`, jobID).
		Scan(&item.ID, &item.WorkspaceID, &item.DocumentID, &item.RequestedBy, &item.Format, &item.ProfileName, &paramJSON, &item.Status, &item.ResultKey, &item.CreatedAt, &item.FinishedAt, &item.Error)
	if err != nil {
		return item, err
	}
	item.Parameters = map[string]any{}
	_ = json.Unmarshal([]byte(paramJSON), &item.Parameters)
	return item, nil
}

func UpdateExportJobResult(db *sql.DB, jobID, status, resultKey, finishedAt, errorMessage string) error {
	_, err := db.Exec(`update export_jobs set status = ?, result_key = ?, finished_at = ?, error_message = ? where id = ?`,
		status, resultKey, finishedAt, errorMessage, jobID)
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
