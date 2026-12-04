package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const attachmentColumns = `id, workspace_id, document_id, original_name, content_type, storage_key, size_bytes, checksum, source_kind, created_at`

func CreateAttachment(db *sql.DB, item domain.Attachment) error {
	if item.CreatedAt == "" {
		item.CreatedAt = nowRFC3339()
	}
	_, err := db.Exec(`insert into attachments (`+attachmentColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.DocumentID, item.OriginalName, item.ContentType, item.StorageKey, item.SizeBytes, item.Checksum, item.SourceKind, item.CreatedAt)
	return err
}

func GetAttachmentByID(db *sql.DB, attachmentID string) (domain.Attachment, error) {
	return scanAttachment(db.QueryRow(`select `+attachmentColumns+` from attachments where id = ?`, attachmentID))
}

func GetAttachmentForWorkspace(db *sql.DB, workspaceID, attachmentID string) (domain.Attachment, error) {
	return scanAttachment(db.QueryRow(`select `+attachmentColumns+` from attachments where workspace_id = ? and id = ?`, workspaceID, attachmentID))
}

func scanAttachment(row rowScanner) (domain.Attachment, error) {
	var item domain.Attachment
	err := row.Scan(&item.ID, &item.WorkspaceID, &item.DocumentID, &item.OriginalName, &item.ContentType, &item.StorageKey, &item.SizeBytes, &item.Checksum, &item.SourceKind, &item.CreatedAt)
	return item, err
}
