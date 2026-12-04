package store

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const processingJobColumns = `id, workspace_id, requested_by, kind, payload_json, status, result_key, result_json, error_code, error_message, attempts, available_at, claimed_by, claimed_at, created_at, started_at, finished_at, updated_at`

func CreateProcessingJob(db *sql.DB, item domain.ProcessingJob) error {
	return createProcessingJob(db, item)
}

func CreateProcessingJobTx(tx *sql.Tx, item domain.ProcessingJob) error {
	return createProcessingJob(tx, item)
}

type sqlExecutor interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func createProcessingJob(db sqlExecutor, item domain.ProcessingJob) error {
	if item.Status == "" {
		item.Status = "queued"
	}
	if item.CreatedAt == "" {
		item.CreatedAt = nowRFC3339()
	}
	if item.UpdatedAt == "" {
		item.UpdatedAt = item.CreatedAt
	}
	if item.AvailableAt == "" {
		item.AvailableAt = item.CreatedAt
	}
	_, err := db.Exec(`insert into processing_jobs (`+processingJobColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.RequestedBy, item.Kind, encodeJSON(item.Payload), item.Status, item.ResultKey, encodeJSON(item.Result), item.ErrorCode, item.Error, item.Attempts, item.AvailableAt, item.ClaimedBy, item.ClaimedAt, item.CreatedAt, item.StartedAt, item.FinishedAt, item.UpdatedAt)
	return err
}

func GetProcessingJob(db *sql.DB, jobID string) (domain.ProcessingJob, error) {
	return scanProcessingJob(db.QueryRow(`select `+processingJobColumns+` from processing_jobs where id = ?`, jobID))
}

func GetProcessingJobForWorkspace(db *sql.DB, workspaceID, jobID string) (domain.ProcessingJob, error) {
	return scanProcessingJob(db.QueryRow(`select `+processingJobColumns+` from processing_jobs where workspace_id = ? and id = ?`, workspaceID, jobID))
}

func ClaimProcessingJob(db *sql.DB, jobID, workerID, claimedAt string) (domain.ProcessingJob, error) {
	if claimedAt == "" {
		claimedAt = nowRFC3339()
	}
	return scanProcessingJob(db.QueryRow(`
		update processing_jobs
		set status = 'running', claimed_by = ?, claimed_at = ?, started_at = ?, updated_at = ?, attempts = attempts + 1
		where id = ? and status = 'queued' and (available_at = '' or available_at <= ?)
		returning `+processingJobColumns,
		workerID, claimedAt, claimedAt, claimedAt, jobID, claimedAt))
}

func ClaimNextProcessingJob(db *sql.DB, workerID, claimedAt string) (domain.ProcessingJob, error) {
	if claimedAt == "" {
		claimedAt = nowRFC3339()
	}
	return scanProcessingJob(db.QueryRow(`
		update processing_jobs
		set status = 'running', claimed_by = ?, claimed_at = ?, started_at = ?, updated_at = ?, attempts = attempts + 1
		where id = (
			select id from processing_jobs
			where status = 'queued' and (available_at = '' or available_at <= ?)
			order by created_at asc, id asc
			limit 1
		) and status = 'queued'
		returning `+processingJobColumns,
		workerID, claimedAt, claimedAt, claimedAt, claimedAt))
}

func ClaimNextProcessingJobOfKinds(db *sql.DB, workerID, claimedAt string, kinds ...string) (domain.ProcessingJob, error) {
	if len(kinds) == 0 {
		return domain.ProcessingJob{}, sql.ErrNoRows
	}
	if claimedAt == "" {
		claimedAt = nowRFC3339()
	}
	placeholders := make([]string, len(kinds))
	args := []any{workerID, claimedAt, claimedAt, claimedAt, claimedAt}
	for i, kind := range kinds {
		placeholders[i] = "?"
		args = append(args, kind)
	}
	query := fmt.Sprintf(`
		update processing_jobs
		set status = 'running', claimed_by = ?, claimed_at = ?, started_at = ?, updated_at = ?, attempts = attempts + 1
		where id = (
			select id from processing_jobs
			where status = 'queued' and (available_at = '' or available_at <= ?)
				and kind in (%s)
			order by created_at asc, id asc
			limit 1
		) and status = 'queued'
		returning `+processingJobColumns, strings.Join(placeholders, ","))
	return scanProcessingJob(db.QueryRow(query, args...))
}

func UpdateProcessingJobResult(db *sql.DB, jobID, status, resultKey string, result map[string]any, finishedAt, errorMessage string) error {
	if finishedAt == "" {
		finishedAt = nowRFC3339()
	}
	res, err := db.Exec(`update processing_jobs set status = ?, result_key = ?, result_json = ?, error_code = '', error_message = ?, finished_at = ?, updated_at = ? where id = ?`,
		status, resultKey, encodeJSON(result), errorMessage, finishedAt, finishedAt, jobID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

func UpdateProcessingJobFailure(db *sql.DB, jobID, errorCode, errorMessage, finishedAt string) error {
	if finishedAt == "" {
		finishedAt = nowRFC3339()
	}
	res, err := db.Exec(`update processing_jobs set status = 'failed', error_code = ?, error_message = ?, finished_at = ?, updated_at = ? where id = ?`,
		errorCode, errorMessage, finishedAt, finishedAt, jobID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProcessingJob(row rowScanner) (domain.ProcessingJob, error) {
	var item domain.ProcessingJob
	var payloadJSON, resultJSON string
	err := row.Scan(&item.ID, &item.WorkspaceID, &item.RequestedBy, &item.Kind, &payloadJSON, &item.Status, &item.ResultKey, &resultJSON, &item.ErrorCode, &item.Error, &item.Attempts, &item.AvailableAt, &item.ClaimedBy, &item.ClaimedAt, &item.CreatedAt, &item.StartedAt, &item.FinishedAt, &item.UpdatedAt)
	if err != nil {
		return item, err
	}
	item.Payload = jsonMap(payloadJSON)
	item.Result = jsonMap(resultJSON)
	return item, nil
}
