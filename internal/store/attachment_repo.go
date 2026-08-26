package store

import (
	"database/sql"

	"github.com/wayne/vuln_test/internal/domain"
)

func CreateAttachment(db *sql.DB, item domain.Attachment) error {
	_, err := db.Exec(`insert into attachments (id, workspace_id, document_id, original_name, content_type, storage_key, size_bytes, checksum, source_kind) values (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.DocumentID, item.OriginalName, item.ContentType, item.StorageKey, item.SizeBytes, item.Checksum, item.SourceKind)
	return err
}

func GetAttachmentByID(db *sql.DB, attachmentID string) (domain.Attachment, error) {
	var item domain.Attachment
	err := db.QueryRow(`select id, workspace_id, document_id, original_name, content_type, storage_key, size_bytes, checksum, source_kind from attachments where id = ?`, attachmentID).
		Scan(&item.ID, &item.WorkspaceID, &item.DocumentID, &item.OriginalName, &item.ContentType, &item.StorageKey, &item.SizeBytes, &item.Checksum, &item.SourceKind)
	return item, err
}
