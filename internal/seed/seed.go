package seed

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/auth"
	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func deploymentContent(cfg config.Config, suffix, fallback string) string {
	if cfg.DeploymentID != "" {
		return cfg.DeploymentID + suffix
	}
	return fallback
}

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
	for _, membership := range AdditionalMemberships {
		if err := store.CreateMembership(db, domain.Membership{
			ID: membership.ID, WorkspaceID: membership.WorkspaceID, UserID: membership.UserID,
			Role: membership.Role, Title: membership.Title, Status: "active",
			Profile: map[string]any{"title": membership.Title}, Preferences: map[string]any{"timezone": "Asia/Shanghai"},
		}); err != nil {
			return err
		}
	}

	templates := []domain.Template{
		{ID: "tpl-atlas-1", WorkspaceID: "ws-atlas", Name: "Atlas Brief", Engine: "text-template", Entrypoint: "builtin/layout.tmpl", PartialRef: "partials/atlas-footer.txt", Content: "{{.Title}}\n{{.Body}}\n{{template \"footer\" .}}", PreviewSource: "Atlas preview content", CreatedBy: "m-user-ethan", Kind: "document", Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: "tpl-northstar-1", WorkspaceID: "ws-northstar", Name: "Northstar Deck", Engine: "text-template", Entrypoint: "builtin/layout.tmpl", PartialRef: "partials/northstar-footer.txt", Content: "{{.Title}}\n{{.Body}}\n{{template \"footer\" .}}", PreviewSource: "Northstar preview content", CreatedBy: "m-user-leo", Kind: "document", Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: "tpl-cedar-1", WorkspaceID: "ws-cedar", Name: "Cedar Vendor Review", Engine: "text-template", Entrypoint: "builtin/layout.tmpl", PartialRef: "partials/cedar-footer.txt", Content: "{{.Title}}\n{{.Body}}\n{{template \"footer\" .}}", PreviewSource: "Cedar preview content", CreatedBy: "m-user-maya", Kind: "document", Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: "tpl-atlas-delivery-base", WorkspaceID: "ws-atlas", Name: "Delivery Base", Engine: "text-template", Entrypoint: "builtin/layout.tmpl", PartialRef: "partials/atlas-footer.txt", Content: "{{.Title}}\n{{.Body}}\n{{template \"footer\" .}}", PreviewSource: "Delivery preview content", CreatedBy: "m-user-olivia", Kind: "delivery", Status: "active", CreatedAt: now, UpdatedAt: now},
	}
	for _, item := range templates {
		if err := store.CreateTemplate(db, item); err != nil {
			return err
		}
	}

	documents := []domain.Document{
		{ID: "doc-atlas-1", WorkspaceID: "ws-atlas", Slug: "weekly-brief", Title: "Weekly Brief", BodySource: "Atlas weekly intelligence summary", TemplateID: "tpl-atlas-1", OwnerMembershipID: "m-user-ethan", Visibility: "workspace", Status: "published", CreatedAt: now, UpdatedAt: now},
		{ID: "doc-atlas-2", WorkspaceID: "ws-atlas", Slug: "field-notes", Title: "Field Notes", BodySource: "Draft field notes for partner review", TemplateID: "tpl-atlas-1", OwnerMembershipID: "m-user-vera", Visibility: "workspace", Status: "draft", CreatedAt: now, UpdatedAt: now},
		{ID: "doc-atlas-shared-slug", WorkspaceID: "ws-atlas", Slug: "studio-plan", Title: "Atlas Studio Plan", BodySource: "Atlas planning notes for partner delivery", TemplateID: "tpl-atlas-1", OwnerMembershipID: "m-user-ethan", Visibility: "workspace", Status: "published", CreatedAt: now, UpdatedAt: now},
		{ID: "doc-northstar-1", WorkspaceID: "ws-northstar", Slug: "studio-plan", Title: "Studio Plan", BodySource: "Northstar production plan\nConfidential launch ledger: " + deploymentContent(cfg, "-launch-ledger", NorthstarLaunchReference), TemplateID: "tpl-northstar-1", OwnerMembershipID: "m-user-leo", Visibility: "private", Status: "published", CreatedAt: now, UpdatedAt: now},
		{ID: "doc-northstar-2", WorkspaceID: "ws-northstar", Slug: "release-checklist", Title: "Release Checklist", BodySource: "Northstar release owners and delivery checklist", TemplateID: "tpl-northstar-1", OwnerMembershipID: "m-user-nora", Visibility: "private", Status: "draft", CreatedAt: now, UpdatedAt: now},
		{ID: "doc-cedar-1", WorkspaceID: "ws-cedar", Slug: "vendor-review", Title: "Vendor Review", BodySource: "Cedar confidential vendor assessment\nProcurement reference: " + deploymentContent(cfg, "-vendor-review", CedarVendorReference), TemplateID: "tpl-cedar-1", OwnerMembershipID: "m-user-maya", Visibility: "private", Status: "published", CreatedAt: now, UpdatedAt: now},
	}
	for _, item := range documents {
		if err := store.CreateDocument(db, item); err != nil {
			return err
		}
	}

	aboutURL := fmt.Sprintf("http://127.0.0.1:%d/api/system/about", cfg.HTTPPort)
	integrations := []domain.IntegrationEndpoint{
		{ID: "int-atlas-1", WorkspaceID: "ws-atlas", Kind: "fetcher", DisplayName: "Atlas Connectivity Check", TargetURL: aboutURL, AllowOrigin: cfg.BaseURL(), SecretRef: "runtime/integrations/atlas/connectivity", Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: "int-northstar-1", WorkspaceID: "ws-northstar", Kind: "fetcher", DisplayName: "Northstar Connectivity Check", TargetURL: aboutURL, AllowOrigin: cfg.BaseURL(), SecretRef: "runtime/integrations/northstar/connectivity", SharedSecret: cfg.IntegrationBootstrapSecret, Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: "int-cedar-1", WorkspaceID: "ws-cedar", Kind: "fetcher", DisplayName: "Cedar Connectivity Check", TargetURL: aboutURL, AllowOrigin: cfg.BaseURL(), SecretRef: "runtime/integrations/cedar/connectivity", Status: "active", CreatedAt: now, UpdatedAt: now},
	}
	for _, item := range integrations {
		if err := store.CreateIntegration(db, item); err != nil {
			return err
		}
	}
	for _, workspace := range Workspaces {
		if _, err := db.Exec(`insert into automation_policies (workspace_id, driver, use_sandbox, settings_json, updated_at) values (?, 'sandbox', 1, '{"layout":"standard"}', ?)`, workspace.ID, now); err != nil {
			return err
		}
		keyMaterial := fmt.Sprintf("%x", sha256.Sum256([]byte(cfg.IntegrationBootstrapSecret+"/manifest-signing/"+workspace.ID)))
		if _, err := db.Exec(`insert into signing_keys (id, workspace_id, key_name, key_material, active, created_at) values (?, ?, 'default', ?, 1, ?)`, "key-"+workspace.ID, workspace.ID, keyMaterial, now); err != nil {
			return err
		}
	}
	quotaSeeds := []struct {
		workspaceID string
		limit       int
		used        int
	}{
		{workspaceID: "ws-atlas", limit: 20, used: 18},
		{workspaceID: "ws-northstar", limit: 100, used: 12},
		{workspaceID: "ws-cedar", limit: 50, used: 4},
	}
	for _, quota := range quotaSeeds {
		if _, err := db.Exec(`insert into workspace_quotas (workspace_id, task_limit, task_used, updated_at) values (?, ?, ?, ?)`, quota.workspaceID, quota.limit, quota.used, now); err != nil {
			return err
		}
	}

	profiles := []domain.ExportProfile{
		{ID: "profile-atlas-standard", WorkspaceID: "ws-atlas", Name: "portable", Format: "txt", CommandTemplate: `/usr/bin/printf 'title=%s\noutput=%s\n' "{{.Title}}" "{{.OutputName}}"`, Settings: map[string]any{"renderer": "/usr/bin/printf", "layout": "brief", "include_cover": false, "output_name": "weekly-brief"}, Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: "profile-atlas-archive", WorkspaceID: "ws-atlas", Name: "archive-cover", Format: "zip", ParentID: "profile-atlas-standard", CommandTemplate: `/usr/bin/printf 'title=%s\noutput=%s\n' "{{.Title}}" "{{.OutputName}}"`, Settings: map[string]any{"renderer": "/usr/bin/printf", "layout": "delivery", "include_cover": true, "output_name": "client-archive"}, Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: "profile-northstar-delivery", WorkspaceID: "ws-northstar", Name: "portable", Format: "txt", CommandTemplate: `/usr/bin/printf 'title=%s\noutput=%s\n' "{{.Title}}" "{{.OutputName}}"`, Settings: map[string]any{"renderer": "/usr/bin/printf", "layout": "studio", "include_cover": false, "output_name": "studio-plan"}, Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: "profile-cedar-review", WorkspaceID: "ws-cedar", Name: "portable", Format: "txt", CommandTemplate: `/usr/bin/printf 'title=%s\noutput=%s\n' "{{.Title}}" "{{.OutputName}}"`, Settings: map[string]any{"renderer": "/usr/bin/printf", "layout": "review", "include_cover": false, "output_name": "vendor-review"}, Status: "active", CreatedAt: now, UpdatedAt: now},
	}
	for _, item := range profiles {
		if err := store.CreateExportProfile(db, item); err != nil {
			return err
		}
	}

	reports := []domain.SavedReport{
		{ID: "report-atlas-weekly", WorkspaceID: "ws-atlas", Name: "Published Weekly Briefs", CreatedBy: "m-user-ethan", Filter: map[string]any{"field": "status", "operator": "eq", "value": "published"}, Format: "csv", OutputName: "published-weekly-briefs", Schedule: "manual", Status: "active", CreatedAt: now, UpdatedAt: now},
		{ID: "report-northstar-delivery", WorkspaceID: "ws-northstar", Name: "Studio Delivery Register", CreatedBy: "m-user-leo", Filter: map[string]any{"field": "status", "operator": "eq", "value": "published"}, Format: "csv", OutputName: "studio-delivery-register", Schedule: "weekly", Status: "active", CreatedAt: now, UpdatedAt: now},
	}
	for _, item := range reports {
		if err := store.CreateSavedReport(db, item); err != nil {
			return err
		}
	}

	assets := []domain.TemplateAsset{
		{ID: "asset-atlas-footer", WorkspaceID: "ws-atlas", TemplateID: "tpl-atlas-1", Alias: "footer", SourceRef: "partials/atlas-footer.txt", AssetKind: "partial", CreatedBy: "m-user-ethan", CreatedAt: now, UpdatedAt: now},
		{ID: "asset-northstar-footer", WorkspaceID: "ws-northstar", TemplateID: "tpl-northstar-1", Alias: "footer", SourceRef: "partials/northstar-footer.txt", AssetKind: "partial", CreatedBy: "m-user-leo", CreatedAt: now, UpdatedAt: now},
		{ID: "asset-cedar-footer", WorkspaceID: "ws-cedar", TemplateID: "tpl-cedar-1", Alias: "footer", SourceRef: "partials/cedar-footer.txt", AssetKind: "partial", CreatedBy: "m-user-maya", CreatedAt: now, UpdatedAt: now},
	}
	for _, item := range assets {
		if err := store.CreateTemplateAsset(db, item); err != nil {
			return err
		}
	}

	packages := []domain.TemplatePackage{
		{ID: "package-atlas-brief", WorkspaceID: "ws-atlas", Name: "Brief Delivery", Manifest: map[string]any{
			"entrypoint": "layout.tmpl",
			"assets":     []map[string]any{{"alias": "footer", "source_ref": "partials/atlas-footer.txt"}},
			"outputs":    []map[string]any{{"name": "brief.html", "template_id": "tpl-atlas-1"}},
		}, StorageKey: "storage/atlas-research/packages/atlas-brief-delivery", Status: "published", CreatedBy: "m-user-ethan", CreatedAt: now, UpdatedAt: now, PublishedAt: now},
	}
	for _, item := range packages {
		if err := store.CreateTemplatePackage(db, item); err != nil {
			return err
		}
	}

	exportResultKey := filepath.Join("exports", "job-atlas-shared.txt")
	if err := store.CreateExportJob(db, domain.ExportJob{
		ID: "job-atlas-shared", WorkspaceID: "ws-atlas", DocumentID: "doc-atlas-1", RequestedBy: "m-user-ethan",
		Format: "txt", ProfileName: "portable", ProfileID: "profile-atlas-standard", OutputName: "weekly-brief.txt",
		Parameters: map[string]any{"section": "summary"}, Status: "completed", ResultKey: exportResultKey,
		CreatedAt: now, UpdatedAt: now, FinishedAt: now,
	}); err != nil {
		return err
	}
	if err := store.CreateProcessingJob(db, domain.ProcessingJob{
		ID: "job-atlas-shared", WorkspaceID: "ws-atlas", RequestedBy: "m-user-ethan", Kind: domain.JobKindDocumentExport,
		Payload: map[string]any{"document_id": "doc-atlas-1", "format": "txt", "profile_name": "portable", "output_name": "weekly-brief.txt"},
		Status:  "completed", ResultKey: exportResultKey, Result: map[string]any{"resource_id": "job-atlas-shared", "summary": "export completed", "artifacts": []string{"artifact-atlas-shared"}},
		Attempts: 1, AvailableAt: now, ClaimedBy: "seed", ClaimedAt: now, CreatedAt: now, StartedAt: now, FinishedAt: now, UpdatedAt: now,
	}); err != nil {
		return err
	}
	return nil
}

func SeedRuntimeFixtures(db *sql.DB, cfg config.Config) error {
	for rel, content := range RuntimeFiles {
		target := filepath.Join(cfg.StorageDir, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := runtime.WriteFile(target, []byte(content)); err != nil {
			return err
		}
	}

	attachments := []struct {
		item    domain.Attachment
		content string
	}{
		{item: domain.Attachment{ID: "att-atlas-seeded-1", WorkspaceID: "ws-atlas", DocumentID: "doc-atlas-1", OriginalName: "reference-brief.txt", ContentType: "text/plain; charset=utf-8", StorageKey: filepath.Join("storage", "atlas-research", "attachments", "reference-brief.txt"), Checksum: "seeded-reference-brief", SourceKind: "generated"}, content: deploymentContent(cfg, "-reference-brief", "Atlas reference brief for baseline download flows")},
		{item: domain.Attachment{ID: "att-northstar-seeded-1", WorkspaceID: "ws-northstar", DocumentID: "doc-northstar-1", OriginalName: "launch-checklist.txt", ContentType: "text/plain; charset=utf-8", StorageKey: filepath.Join("storage", "northstar-studio", "attachments", "launch-checklist.txt"), Checksum: "seeded-launch-checklist", SourceKind: "generated"}, content: deploymentContent(cfg, "-launch-checklist", "Northstar confidential launch checklist\nReference: "+NorthstarLaunchReference)},
		{item: domain.Attachment{ID: "att-cedar-seeded-1", WorkspaceID: "ws-cedar", DocumentID: "doc-cedar-1", OriginalName: "vendor-assessment.txt", ContentType: "text/plain; charset=utf-8", StorageKey: filepath.Join("storage", "cedar-ops", "attachments", "vendor-assessment.txt"), Checksum: "seeded-vendor-assessment", SourceKind: "generated"}, content: deploymentContent(cfg, "-vendor-assessment", "Cedar confidential vendor assessment\nReference: "+CedarVendorReference)},
	}
	for _, seeded := range attachments {
		item := seeded.item
		content := []byte(seeded.content)
		target := filepath.Join(cfg.DataRoot, item.StorageKey)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, content, 0o644); err != nil {
			return err
		}
		item.SizeBytes = int64(len(content))
		item.Checksum = fmt.Sprintf("%x", sha256.Sum256(content))
		if err := store.CreateAttachment(db, item); err != nil {
			return err
		}
	}

	exportContent := []byte("Weekly Brief\nAtlas weekly intelligence summary\n")
	exportKey := filepath.Join("exports", "job-atlas-shared.txt")
	exportPath := filepath.Join(cfg.DataRoot, exportKey)
	if err := os.MkdirAll(filepath.Dir(exportPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(exportPath, exportContent, 0o644); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := store.CreateExportArtifact(db, domain.ExportArtifact{
		ID: "export-artifact-atlas-shared", JobID: "job-atlas-shared", WorkspaceID: "ws-atlas", StorageKey: exportKey,
		DownloadToken: "download-atlas-weekly", ContentType: "text/plain; charset=utf-8", CreatedAt: now,
	}); err != nil {
		return err
	}
	return store.CreateArtifact(db, domain.Artifact{
		ID: "artifact-atlas-shared", JobID: "job-atlas-shared", WorkspaceID: "ws-atlas", Name: "weekly-brief.txt",
		Kind: "export", StorageKey: exportKey, ContentType: "text/plain; charset=utf-8", SizeBytes: int64(len(exportContent)),
		Checksum: fmt.Sprintf("%x", sha256.Sum256(exportContent)), CreatedAt: now,
	})
}
