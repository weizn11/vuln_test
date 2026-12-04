package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const shareGrantColumns = `id, token, source_job_id, workspace_id, status, allow_clone, created_by, created_at, expires_at, revoked_at`

func CreateShareGrant(db *sql.DB, item domain.ShareGrant) error {
	if item.Status == "" {
		item.Status = "active"
	}
	if item.CreatedAt == "" {
		item.CreatedAt = nowRFC3339()
	}
	_, err := db.Exec(`insert into share_grants (`+shareGrantColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.Token, item.SourceJobID, item.WorkspaceID, item.Status, item.AllowClone, item.CreatedBy, item.CreatedAt, item.ExpiresAt, item.RevokedAt)
	return err
}

func GetShareGrantByToken(db *sql.DB, token string) (domain.ShareGrant, error) {
	return scanShareGrant(db.QueryRow(`select `+shareGrantColumns+` from share_grants where token = ?`, token))
}

func GetShareGrant(db *sql.DB, grantID string) (domain.ShareGrant, error) {
	return scanShareGrant(db.QueryRow(`select `+shareGrantColumns+` from share_grants where id = ?`, grantID))
}

func GetShareGrantForSourceJob(db *sql.DB, sourceJobID string) (domain.ShareGrant, error) {
	return scanShareGrant(db.QueryRow(`select `+shareGrantColumns+` from share_grants where source_job_id = ? and status = 'active' order by created_at desc, id asc limit 1`, sourceJobID))
}

func UpdateShareGrantStatus(db *sql.DB, grantID, status, revokedAt string) error {
	_, err := db.Exec(`update share_grants set status = ?, revoked_at = ? where id = ?`, status, revokedAt, grantID)
	return err
}

func scanShareGrant(row rowScanner) (domain.ShareGrant, error) {
	var item domain.ShareGrant
	err := row.Scan(&item.ID, &item.Token, &item.SourceJobID, &item.WorkspaceID, &item.Status, &item.AllowClone, &item.CreatedBy, &item.CreatedAt, &item.ExpiresAt, &item.RevokedAt)
	return item, err
}
