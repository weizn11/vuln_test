package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const invitationColumns = `id, token, email, workspace_id, role, status, invited_by, created_at, expires_at, accepted_by, accepted_at`

func CreateInvitation(db *sql.DB, item domain.Invitation) error {
	if item.Status == "" {
		item.Status = "pending"
	}
	if item.CreatedAt == "" {
		item.CreatedAt = nowRFC3339()
	}
	_, err := db.Exec(`insert into invitations (`+invitationColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.Token, item.Email, item.WorkspaceID, item.Role, item.Status, item.InvitedBy, item.CreatedAt, item.ExpiresAt, item.AcceptedBy, item.AcceptedAt)
	return err
}

func GetInvitationByToken(db *sql.DB, token string) (domain.Invitation, error) {
	return scanInvitation(db.QueryRow(`select `+invitationColumns+` from invitations where token = ?`, token))
}

func GetInvitation(db *sql.DB, invitationID string) (domain.Invitation, error) {
	return scanInvitation(db.QueryRow(`select `+invitationColumns+` from invitations where id = ?`, invitationID))
}

func ListInvitations(db *sql.DB, workspaceID string) ([]domain.Invitation, error) {
	rows, err := db.Query(`select `+invitationColumns+` from invitations where workspace_id = ? order by created_at desc, id asc`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.Invitation
	for rows.Next() {
		item, err := scanInvitation(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func UpdateInvitationStatus(db *sql.DB, invitationID, status, acceptedBy, acceptedAt string) error {
	return updateInvitationStatus(db, invitationID, status, acceptedBy, acceptedAt)
}

func UpdateInvitationStatusTx(tx *sql.Tx, invitationID, status, acceptedBy, acceptedAt string) error {
	return updateInvitationStatus(tx, invitationID, status, acceptedBy, acceptedAt)
}

func updateInvitationStatus(db sqlExecutor, invitationID, status, acceptedBy, acceptedAt string) error {
	_, err := db.Exec(`update invitations set status = ?, accepted_by = ?, accepted_at = ? where id = ?`, status, acceptedBy, acceptedAt, invitationID)
	return err
}

func scanInvitation(row rowScanner) (domain.Invitation, error) {
	var item domain.Invitation
	err := row.Scan(&item.ID, &item.Token, &item.Email, &item.WorkspaceID, &item.Role, &item.Status, &item.InvitedBy, &item.CreatedAt, &item.ExpiresAt, &item.AcceptedBy, &item.AcceptedAt)
	return item, err
}
