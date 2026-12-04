package imports

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/store"
)

func workspaceSlugByID(db *sql.DB, workspaceID string) (string, error) {
	workspace, err := store.WorkspaceByID(db, workspaceID)
	return workspace.Slug, err
}

func saveBatchManifest(db *sql.DB, batchID string, manifest map[string]any) error {
	return store.UpdateImportBatchManifest(db, batchID, manifest)
}
