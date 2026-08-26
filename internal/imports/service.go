package imports

import (
	"database/sql"
	"os"
	"path/filepath"
	"time"

	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/domain"
	"github.com/wayne/vuln_test/internal/store"
)

func Submit(db *sql.DB, cfg config.Config, workspaceSlug, submittedBy, importKind, archiveName string, body []byte) (domain.ImportBatch, error) {
	workspace, err := store.WorkspaceBySlug(db, workspaceSlug)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	item := domain.ImportBatch{
		ID:          "imp-" + time.Now().UTC().Format("20060102150405.000000000"),
		WorkspaceID: workspace.ID,
		ArchiveName: archiveName,
		SubmittedBy: submittedBy,
		ImportKind:  importKind,
		StagingKey:  filepath.Join("uploads", "imports", workspaceSlug, archiveName),
		Status:      "uploaded",
		CreatedAt:   now,
	}
	target := filepath.Join(cfg.DataRoot, item.StagingKey)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return domain.ImportBatch{}, err
	}
	if err := os.WriteFile(target, body, 0o644); err != nil {
		return domain.ImportBatch{}, err
	}
	if err := store.CreateImportBatch(db, item); err != nil {
		return domain.ImportBatch{}, err
	}
	if _, err := UnpackArchive(cfg, item); err != nil {
		_ = store.UpdateImportBatchStatus(db, item.ID, "failed", time.Now().UTC().Format(time.RFC3339))
		return domain.ImportBatch{}, err
	}
	item.Status = "applied"
	item.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	if err := store.UpdateImportBatchStatus(db, item.ID, item.Status, item.FinishedAt); err != nil {
		return domain.ImportBatch{}, err
	}
	return item, nil
}
