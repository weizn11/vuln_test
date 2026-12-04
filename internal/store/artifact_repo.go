package store

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const artifactColumns = `id, job_id, workspace_id, name, kind, storage_key, content_type, size_bytes, checksum, created_at`

func CreateArtifact(db *sql.DB, item domain.Artifact) error {
	if item.CreatedAt == "" {
		item.CreatedAt = nowRFC3339()
	}
	_, err := db.Exec(`insert into artifacts (`+artifactColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.JobID, item.WorkspaceID, item.Name, item.Kind, item.StorageKey, item.ContentType, item.SizeBytes, item.Checksum, item.CreatedAt)
	return err
}

func ListArtifactsByJob(db *sql.DB, jobID string) ([]domain.Artifact, error) {
	rows, err := db.Query(`select `+artifactColumns+` from artifacts where job_id = ? order by created_at asc, id asc`, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.Artifact
	for rows.Next() {
		item, err := scanArtifact(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func GetArtifactByID(db *sql.DB, artifactID string) (domain.Artifact, error) {
	return scanArtifact(db.QueryRow(`select `+artifactColumns+` from artifacts where id = ?`, artifactID))
}

func GetArtifactForWorkspace(db *sql.DB, workspaceID, artifactID string) (domain.Artifact, error) {
	return scanArtifact(db.QueryRow(`select `+artifactColumns+` from artifacts where workspace_id = ? and id = ?`, workspaceID, artifactID))
}

func GetArtifactForJob(db *sql.DB, jobID, artifactID string) (domain.Artifact, error) {
	return scanArtifact(db.QueryRow(`select `+artifactColumns+` from artifacts where job_id = ? and id = ?`, jobID, artifactID))
}

func scanArtifact(row rowScanner) (domain.Artifact, error) {
	var item domain.Artifact
	err := row.Scan(&item.ID, &item.JobID, &item.WorkspaceID, &item.Name, &item.Kind, &item.StorageKey, &item.ContentType, &item.SizeBytes, &item.Checksum, &item.CreatedAt)
	return item, err
}
