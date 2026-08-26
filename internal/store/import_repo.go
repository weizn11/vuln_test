package store

import (
	"database/sql"

	"github.com/wayne/vuln_test/internal/domain"
)

func CreateImportBatch(db *sql.DB, item domain.ImportBatch) error {
	_, err := db.Exec(`insert into import_batches (id, workspace_id, archive_name, submitted_by, import_kind, staging_key, status, created_at, finished_at) values (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.ArchiveName, item.SubmittedBy, item.ImportKind, item.StagingKey, item.Status, item.CreatedAt, item.FinishedAt)
	return err
}

func GetImportBatch(db *sql.DB, batchID string) (domain.ImportBatch, error) {
	var item domain.ImportBatch
	err := db.QueryRow(`select id, workspace_id, archive_name, submitted_by, import_kind, staging_key, status, created_at, finished_at from import_batches where id = ?`, batchID).
		Scan(&item.ID, &item.WorkspaceID, &item.ArchiveName, &item.SubmittedBy, &item.ImportKind, &item.StagingKey, &item.Status, &item.CreatedAt, &item.FinishedAt)
	return item, err
}

func UpdateImportBatchStatus(db *sql.DB, batchID, status, finishedAt string) error {
	_, err := db.Exec(`update import_batches set status = ?, finished_at = ? where id = ?`, status, finishedAt, batchID)
	return err
}
