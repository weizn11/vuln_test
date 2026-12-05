// Package renderconfig loads and composes automation rendering settings.
package renderconfig

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/weizn11/atlas-local-docs/internal/policy"
)

// Default returns the process baseline for automation rendering.
func Default() policy.Settings {
	return policy.Settings{Driver: "sandbox", UseSandbox: true}
}

// Resolve reloads workspace policy and the current engine label, then composes
// them using the rules selected for the job category.
func Resolve(ctx context.Context, db *sql.DB, workspaceID, documentID, category string, strict bool) (policy.Settings, error) {
	if db == nil {
		return policy.Settings{}, errors.New("automation storage is not configured")
	}
	merge := policy.Merge
	if strict {
		merge = policy.MergeStrict
	}
	settings := Default()

	var rawSettings string
	var workspaceSettings policy.Settings
	err := db.QueryRowContext(ctx, `
		select driver, use_sandbox, settings_json
		from automation_policies where workspace_id = ?
	`, workspaceID).Scan(&workspaceSettings.Driver, &workspaceSettings.UseSandbox, &rawSettings)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return policy.Settings{}, fmt.Errorf("load workspace automation policy: %w", err)
	}
	if err == nil {
		driver, useSandbox := workspaceSettings.Driver, workspaceSettings.UseSandbox
		if err := json.Unmarshal([]byte(rawSettings), &workspaceSettings); err != nil {
			return policy.Settings{}, fmt.Errorf("decode workspace automation policy: %w", err)
		}
		workspaceSettings.Driver = driver
		workspaceSettings.UseSandbox = useSandbox
		settings = merge(settings, workspaceSettings)
	}

	var labelValue string
	err = db.QueryRowContext(ctx, `
		select value from document_labels
		where document_id = ? and name = 'engine' and category = ?
	`, documentID, category).Scan(&labelValue)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return policy.Settings{}, fmt.Errorf("load document automation label: %w", err)
	}
	if err == nil {
		settings = merge(settings, policy.Settings{Driver: labelValue})
	}
	return settings, nil
}
