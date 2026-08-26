package seed

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wayne/vuln_test/internal/auth"
	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/domain"
	"github.com/wayne/vuln_test/internal/runtime"
	"github.com/wayne/vuln_test/internal/store"
)

func SeedBaseline(db *sql.DB, cfg config.Config) error {
	now := time.Now().UTC().Format(time.RFC3339)

	for _, ws := range Workspaces {
		if _, err := db.Exec(`insert into workspaces (id, slug, name, status, created_at) values (?, ?, ?, ?, ?)`,
			ws.ID, ws.Slug, ws.Name, ws.Status, now); err != nil {
			return err
		}
	}

	passwordHash, err := auth.HashPassword(auth.DemoPassword)
	if err != nil {
		return err
	}

	for _, user := range Users {
		if _, err := db.Exec(`insert into users (id, email, password_hash, display_name, status) values (?, ?, ?, ?, 'active')`,
			user.ID, user.Email, passwordHash, user.DisplayName); err != nil {
			return err
		}
		profileJSON, _ := json.Marshal(map[string]any{
			"display_name": user.DisplayName,
			"title":        user.Title,
		})
		prefJSON, _ := json.Marshal(map[string]any{"timezone": "Asia/Shanghai"})
		if _, err := db.Exec(`insert into memberships (id, workspace_id, user_id, role, profile_json, status, title, preferences_json) values (?, ?, ?, ?, ?, 'active', ?, ?)`,
			"m-"+user.ID, user.WorkspaceID, user.ID, user.Role, string(profileJSON), user.Title, string(prefJSON)); err != nil {
			return err
		}
	}

	if _, err := db.Exec(`insert into documents (id, workspace_id, slug, title, body_source, template_id, owner_membership_id, visibility, status) values
		('doc-atlas-1', 'ws-atlas', 'weekly-brief', 'Weekly Brief', 'Atlas weekly intelligence summary', 'tpl-atlas-1', 'm-user-ethan', 'workspace', 'published'),
		('doc-atlas-2', 'ws-atlas', 'field-notes', 'Field Notes', 'Draft field notes for partner review', 'tpl-atlas-1', 'm-user-vera', 'workspace', 'draft'),
		('doc-northstar-1', 'ws-northstar', 'studio-plan', 'Studio Plan', 'Northstar production plan', 'tpl-northstar-1', 'm-user-leo', 'workspace', 'published')
	`); err != nil {
		return err
	}

	if _, err := db.Exec(`insert into templates (id, workspace_id, name, engine, entrypoint, partial_ref, preview_source, created_by) values
		('tpl-atlas-1', 'ws-atlas', 'Atlas Brief', 'text-template', 'builtin/layout.tmpl', 'partials/atlas-footer.txt', 'Atlas preview payload', 'm-user-ethan'),
		('tpl-northstar-1', 'ws-northstar', 'Northstar Deck', 'text-template', 'builtin/layout.tmpl', 'partials/northstar-footer.txt', 'Northstar preview payload', 'm-user-leo')
	`); err != nil {
		return err
	}

	aboutURL := fmt.Sprintf("http://127.0.0.1:%d/api/system/about", cfg.HTTPPort)
	if _, err := db.Exec(`insert into integrations (id, workspace_id, kind, display_name, target_url, shared_secret, status) values
		('int-atlas-1', 'ws-atlas', 'fetcher', 'Atlas Connectivity Check', ?, '', 'active'),
		('int-northstar-1', 'ws-northstar', 'fetcher', 'Northstar Connectivity Check', ?, '', 'active')
	`, aboutURL, aboutURL); err != nil {
		return err
	}

	return nil
}

func SeedRuntimeFixtures(db *sql.DB, cfg config.Config) error {
	for rel, content := range RuntimeFiles {
		if err := runtime.WriteFile(filepath.Join(cfg.StorageDir, rel), []byte(content)); err != nil {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(cfg.StorageDir, rel)), 0o755); err != nil {
				return err
			}
			if err := runtime.WriteFile(filepath.Join(cfg.StorageDir, rel), []byte(content)); err != nil {
				return err
			}
		}
	}

	sampleKey := filepath.Join("storage", "atlas-research", "attachments", "reference-brief.txt")
	samplePath := filepath.Join(cfg.DataRoot, sampleKey)
	if err := os.MkdirAll(filepath.Dir(samplePath), 0o755); err != nil {
		return err
	}
	content := []byte("Atlas reference brief for baseline download flows")
	if err := os.WriteFile(samplePath, content, 0o644); err != nil {
		return err
	}
	item := domain.Attachment{
		ID:           "att-atlas-seeded-1",
		WorkspaceID:  "ws-atlas",
		DocumentID:   "doc-atlas-1",
		OriginalName: "reference-brief.txt",
		ContentType:  "text/plain; charset=utf-8",
		StorageKey:   sampleKey,
		SizeBytes:    int64(len(content)),
		Checksum:     "seeded-reference-brief",
		SourceKind:   "generated",
	}
	return store.CreateAttachment(db, item)
}
