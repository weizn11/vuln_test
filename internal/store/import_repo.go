package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const importBatchColumns = `id, workspace_id, archive_name, submitted_by, import_kind, staging_key, manifest_json, status, created_at, finished_at, error_message`

func CreateImportBatch(db *sql.DB, item domain.ImportBatch) error {
	_, err := db.Exec(`insert into import_batches (`+importBatchColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.ArchiveName, item.SubmittedBy, item.ImportKind, item.StagingKey, encodeJSON(item.Manifest), item.Status, item.CreatedAt, item.FinishedAt, item.Error)
	return err
}

func GetImportBatch(db *sql.DB, batchID string) (domain.ImportBatch, error) {
	var item domain.ImportBatch
	var manifestJSON string
	err := db.QueryRow(`select `+importBatchColumns+` from import_batches where id = ?`, batchID).
		Scan(&item.ID, &item.WorkspaceID, &item.ArchiveName, &item.SubmittedBy, &item.ImportKind, &item.StagingKey, &manifestJSON, &item.Status, &item.CreatedAt, &item.FinishedAt, &item.Error)
	if err != nil {
		return item, err
	}
	item.Manifest = jsonMap(manifestJSON)
	return item, nil
}

func UpdateImportBatchManifest(db *sql.DB, batchID string, manifest map[string]any) error {
	_, err := db.Exec(`update import_batches set manifest_json = ? where id = ?`, encodeJSON(manifest), batchID)
	return err
}

func UpdateImportBatchStatus(db *sql.DB, batchID, status, finishedAt string) error {
	_, err := db.Exec(`update import_batches set status = ?, finished_at = ? where id = ?`, status, finishedAt, batchID)
	return err
}

func UpdateImportBatchResult(db *sql.DB, batchID, status, finishedAt, errorMessage string) error {
	_, err := db.Exec(`update import_batches set status = ?, finished_at = ?, error_message = ? where id = ?`, status, finishedAt, errorMessage, batchID)
	return err
}
