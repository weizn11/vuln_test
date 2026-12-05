package automation

import (
	"context"
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/automation/renderconfig"
	"github.com/weizn11/atlas-local-docs/internal/policy"
)

// DefaultSettings returns the process baseline for automation rendering.
func DefaultSettings() policy.Settings {
	return renderconfig.Default()
}

// ResolveSettings reloads workspace policy and the current engine label, then
// composes them using the rules selected for the job category.
func ResolveSettings(ctx context.Context, db *sql.DB, workspaceID, documentID, category string, strict bool) (policy.Settings, error) {
	return renderconfig.Resolve(ctx, db, workspaceID, documentID, category, strict)
}
