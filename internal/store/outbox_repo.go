package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const outboxColumns = `id, job_id, status, available_at, claimed_at, created_at`

func CreateOutboxItem(db *sql.DB, item domain.OutboxItem) error {
	return createOutboxItem(db, item)
}

func CreateOutboxItemTx(tx *sql.Tx, item domain.OutboxItem) error {
	return createOutboxItem(tx, item)
}

func createOutboxItem(db sqlExecutor, item domain.OutboxItem) error {
	if item.Status == "" {
		item.Status = "queued"
	}
	if item.CreatedAt == "" {
		item.CreatedAt = nowRFC3339()
	}
	if item.AvailableAt == "" {
		item.AvailableAt = item.CreatedAt
	}
	_, err := db.Exec(`insert into processing_outbox (`+outboxColumns+`) values (?, ?, ?, ?, ?, ?)`,
		item.ID, item.JobID, item.Status, item.AvailableAt, item.ClaimedAt, item.CreatedAt)
	return err
}

func EnqueueProcessingJob(db *sql.DB, job domain.ProcessingJob, item domain.OutboxItem) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := createProcessingJob(tx, job); err != nil {
		return err
	}
	if item.ID == "" {
		item.ID = "outbox-" + job.ID
	}
	item.JobID = job.ID
	if err := createOutboxItem(tx, item); err != nil {
		return err
	}
	return tx.Commit()
}

func GetOutboxItemByJob(db *sql.DB, jobID string) (domain.OutboxItem, error) {
	return scanOutboxItem(db.QueryRow(`select `+outboxColumns+` from processing_outbox where job_id = ?`, jobID))
}

func ClaimNextOutboxItem(db *sql.DB, claimedAt string) (domain.OutboxItem, error) {
	if claimedAt == "" {
		claimedAt = nowRFC3339()
	}
	return scanOutboxItem(db.QueryRow(`
		update processing_outbox set status = 'running', claimed_at = ?
		where id = (
			select id from processing_outbox
			where status = 'queued' and (available_at = '' or available_at <= ?)
			order by created_at asc, id asc limit 1
		) and status = 'queued'
		returning `+outboxColumns, claimedAt, claimedAt))
}

func UpdateOutboxItemStatus(db *sql.DB, jobID, status string) error {
	_, err := db.Exec(`update processing_outbox set status = ? where job_id = ?`, status, jobID)
	return err
}

func scanOutboxItem(row rowScanner) (domain.OutboxItem, error) {
	var item domain.OutboxItem
	err := row.Scan(&item.ID, &item.JobID, &item.Status, &item.AvailableAt, &item.ClaimedAt, &item.CreatedAt)
	return item, err
}
