package store

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

func openFoundationDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if err := Migrate(db); err != nil {
		db.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func addWorkspaceAndMember(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`insert into workspaces (id, slug, name, status, created_at) values ('ws-atlas', 'atlas-research', 'Atlas Research', 'active', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`insert into users (id, email, password_hash, display_name, status) values ('user-ethan', 'ethan@atlas.local', 'hash', 'Ethan Cole', 'active')`); err != nil {
		t.Fatal(err)
	}
	if err := CreateMembership(db, domain.Membership{ID: "m-user-ethan", WorkspaceID: "ws-atlas", UserID: "user-ethan", Role: "editor", Title: "Analyst"}); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateUpgradesLegacyDatabase(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	legacy, err := os.ReadFile(filepath.Join("..", "..", "migrations", "001_init.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(legacy)); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err != nil {
		t.Fatalf("second migration: %v", err)
	}
	for _, table := range []string{"processing_jobs", "processing_outbox", "artifacts", "saved_reports", "export_profiles", "template_assets", "template_packages", "invitations", "share_grants"} {
		var count int
		if err := db.QueryRow(`select count(*) from sqlite_master where type = 'table' and name = ?`, table).Scan(&count); err != nil || count != 1 {
			t.Fatalf("table %s: count=%d err=%v", table, count, err)
		}
	}
	for _, column := range []struct{ table, name string }{
		{"memberships", "role_version"}, {"documents", "version"}, {"integrations", "allow_origin"},
		{"integrations", "secret_ref"}, {"export_jobs", "source_job_id"}, {"export_jobs", "share_grant_id"},
	} {
		var count int
		if err := db.QueryRow(`select count(*) from pragma_table_info(?) where name = ?`, column.table, column.name).Scan(&count); err != nil || count != 1 {
			t.Fatalf("column %s.%s was not added: %v", column.table, column.name, err)
		}
	}
	if err := CreateIntegration(db, domain.IntegrationEndpoint{ID: "int-atlas", WorkspaceID: "ws-atlas", DisplayName: "Atlas", TargetURL: "http://127.0.0.1/health", AllowOrigin: "http://127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
}

func TestProcessingJobAndArtifactLifecycle(t *testing.T) {
	db := openFoundationDB(t)
	addWorkspaceAndMember(t, db)
	for _, item := range []domain.ProcessingJob{
		{ID: "job-short", WorkspaceID: "ws-atlas", RequestedBy: "m-user-ethan", Kind: domain.JobKindExportRender, Payload: map[string]any{"document_id": "doc-1"}, CreatedAt: "2026-01-01T00:00:01Z"},
		{ID: "job-report", WorkspaceID: "ws-atlas", RequestedBy: "m-user-ethan", Kind: domain.JobKindReportRender, Payload: map[string]any{"report_id": "report-1"}, CreatedAt: "2026-01-01T00:00:02Z"},
	} {
		if err := CreateProcessingJob(db, item); err != nil {
			t.Fatal(err)
		}
	}
	claimed, err := ClaimNextProcessingJobOfKinds(db, "worker-reports", "2026-01-01T00:01:00Z", domain.JobKindReportRender)
	if err != nil {
		t.Fatal(err)
	}
	if claimed.ID != "job-report" || claimed.Status != "running" || claimed.Attempts != 1 || claimed.Payload["report_id"] != "report-1" {
		t.Fatalf("unexpected claim: %+v", claimed)
	}
	if _, err := ClaimProcessingJob(db, "job-report", "worker-other", "2026-01-01T00:01:01Z"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("second claim error = %v", err)
	}
	if err := UpdateProcessingJobResult(db, "job-report", "completed", "exports/report.csv", map[string]any{"resource_id": "report-1"}, "2026-01-01T00:02:00Z", ""); err != nil {
		t.Fatal(err)
	}
	completed, err := GetProcessingJobForWorkspace(db, "ws-atlas", "job-report")
	if err != nil {
		t.Fatal(err)
	}
	if completed.ResultKey != "exports/report.csv" || completed.Result["resource_id"] != "report-1" {
		t.Fatalf("unexpected result: %+v", completed)
	}
	short, err := ClaimNextProcessingJob(db, "worker-inline", "2026-01-01T00:02:01Z")
	if err != nil || short.ID != "job-short" {
		t.Fatalf("short job claim: %+v %v", short, err)
	}
	if err := UpdateProcessingJobFailure(db, "job-short", "render_failed", "renderer exited", "2026-01-01T00:02:02Z"); err != nil {
		t.Fatal(err)
	}
	failed, err := GetProcessingJob(db, "job-short")
	if err != nil || failed.ErrorCode != "render_failed" {
		t.Fatalf("failure result: %+v %v", failed, err)
	}

	for _, item := range []domain.Artifact{
		{ID: "artifact-1", JobID: "job-report", WorkspaceID: "ws-atlas", Name: "report.csv", Kind: "report", StorageKey: "exports/report.csv", ContentType: "text/csv", SizeBytes: 42, Checksum: "abc123", CreatedAt: "2026-01-01T00:02:01Z"},
		{ID: "artifact-2", JobID: "job-report", WorkspaceID: "ws-atlas", Name: "summary.txt", Kind: "summary", StorageKey: "exports/summary.txt", ContentType: "text/plain", CreatedAt: "2026-01-01T00:02:02Z"},
	} {
		if err := CreateArtifact(db, item); err != nil {
			t.Fatal(err)
		}
	}
	artifacts, err := ListArtifactsByJob(db, "job-report")
	if err != nil || len(artifacts) != 2 {
		t.Fatalf("artifacts: %+v %v", artifacts, err)
	}
	if _, err := GetArtifactForWorkspace(db, "ws-other", "artifact-1"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("workspace-scoped artifact error = %v", err)
	}

	if err := EnqueueProcessingJob(db,
		domain.ProcessingJob{ID: "job-probe", WorkspaceID: "ws-atlas", Kind: domain.JobKindIntegrationProbe, Payload: map[string]any{"integration_id": "int-1"}},
		domain.OutboxItem{},
	); err != nil {
		t.Fatal(err)
	}
	outbox, err := ClaimNextOutboxItem(db, "2027-01-01T00:03:00Z")
	if err != nil || outbox.JobID != "job-probe" || outbox.Status != "running" {
		t.Fatalf("outbox: %+v %v", outbox, err)
	}
	if err := UpdateOutboxItemStatus(db, "job-probe", "completed"); err != nil {
		t.Fatal(err)
	}
}

func TestBusinessRepositories(t *testing.T) {
	db := openFoundationDB(t)
	addWorkspaceAndMember(t, db)
	member, err := MembershipForWorkspace(db, "user-ethan", "atlas-research")
	if err != nil || member.RoleVersion != 1 {
		t.Fatalf("membership: %+v %v", member, err)
	}

	document := domain.Document{ID: "doc-1", WorkspaceID: "ws-atlas", Slug: "partner-notes", Title: "Partner Notes", BodySource: "Initial notes", TemplateID: "tpl-1", OwnerMembershipID: "m-user-ethan"}
	if err := CreateDocument(db, document); err != nil {
		t.Fatal(err)
	}
	document, err = UpdateDocumentForWorkspace(db, "ws-atlas", "doc-1", "Partner Review", "Revised notes")
	if err != nil || document.Title != "Partner Review" || document.Version != 2 {
		t.Fatalf("document update: %+v %v", document, err)
	}
	if _, err := GetDocumentForWorkspace(db, "ws-other", "doc-1"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("document ownership error = %v", err)
	}

	template := domain.Template{ID: "tpl-1", WorkspaceID: "ws-atlas", Name: "Partner Brief", Engine: "text-template", PartialRef: "partials/footer.txt", Content: "{{.Title}}", Kind: "document", CreatedBy: "m-user-ethan"}
	if err := CreateTemplate(db, template); err != nil {
		t.Fatal(err)
	}
	if err := UpdateTemplatePartialRef(db, "ws-atlas", "tpl-1", "partials/review-footer.txt", "2026-01-01T01:00:00Z"); err != nil {
		t.Fatal(err)
	}
	template, err = GetTemplate(db, "atlas-research", "tpl-1")
	if err != nil || template.PartialRef != "partials/review-footer.txt" || template.Version != 2 {
		t.Fatalf("template: %+v %v", template, err)
	}

	integration := domain.IntegrationEndpoint{ID: "int-1", WorkspaceID: "ws-atlas", Kind: "fetcher", DisplayName: "Partner Callback", TargetURL: "http://127.0.0.1/health", AllowOrigin: "http://127.0.0.1", SecretRef: "runtime/integrations/partner", ProbeMode: "summary", Schedule: map[string]any{"enabled": true, "interval_seconds": 3600}}
	if err := CreateIntegration(db, integration); err != nil {
		t.Fatal(err)
	}
	integration, err = GetIntegrationInWorkspace(db, "ws-atlas", "int-1")
	if err != nil || integration.Schedule["enabled"] != true {
		t.Fatalf("integration: %+v %v", integration, err)
	}

	report := domain.SavedReport{ID: "report-1", WorkspaceID: "ws-atlas", Name: "Weekly Review", CreatedBy: "m-user-ethan", Filter: map[string]any{"field": "title", "operator": "contains", "value": "weekly"}, Filters: []domain.ReportFilter{{Field: "title", Operator: "contains", Value: "weekly"}}, Format: "csv"}
	if err := CreateSavedReport(db, report); err != nil {
		t.Fatal(err)
	}
	report, err = GetSavedReport(db, "report-1")
	if err != nil || len(report.Filters) != 1 || report.Filters[0].Field != "title" || report.Version != 1 {
		t.Fatalf("saved report: %+v %v", report, err)
	}

	profile := domain.ExportProfile{ID: "profile-1", WorkspaceID: "ws-atlas", Name: "portable", Format: "txt", CommandTemplate: "/usr/bin/printf {{.Title}}", Settings: map[string]any{"renderer": "/usr/bin/printf"}}
	if err := CreateExportProfile(db, profile); err != nil {
		t.Fatal(err)
	}
	profile, err = GetExportProfileForWorkspace(db, "ws-atlas", "profile-1")
	if err != nil || profile.CommandTemplate == "" || profile.Settings["renderer"] != "/usr/bin/printf" {
		t.Fatalf("profile: %+v %v", profile, err)
	}

	asset := domain.TemplateAsset{ID: "asset-1", WorkspaceID: "ws-atlas", TemplateID: "tpl-1", Alias: "footer", SourceRef: "partials/footer.txt", CreatedBy: "m-user-ethan"}
	if err := CreateTemplateAsset(db, asset); err != nil {
		t.Fatal(err)
	}
	asset.SourceRef = "partials/review-footer.txt"
	if err := UpdateTemplateAsset(db, asset); err != nil {
		t.Fatal(err)
	}
	asset, err = GetTemplateAsset(db, "tpl-1", "footer")
	if err != nil || asset.SourceRef != "partials/review-footer.txt" || asset.Version != 2 {
		t.Fatalf("asset: %+v %v", asset, err)
	}

	pkg := domain.TemplatePackage{ID: "package-1", WorkspaceID: "ws-atlas", Name: "Partner Package", Manifest: map[string]any{"entrypoint": "layout.tmpl"}, CreatedBy: "m-user-ethan"}
	if err := CreateTemplatePackage(db, pkg); err != nil {
		t.Fatal(err)
	}
	if err := UpdateTemplatePackageStatus(db, "package-1", "published", "2026-01-01T02:00:00Z"); err != nil {
		t.Fatal(err)
	}
	pkg, err = GetTemplatePackage(db, "package-1")
	if err != nil || pkg.Status != "published" || pkg.Manifest["entrypoint"] != "layout.tmpl" {
		t.Fatalf("package: %+v %v", pkg, err)
	}

	invitation := domain.Invitation{ID: "invite-1", Token: "review-invitation", Email: "parker@cedar.local", WorkspaceID: "ws-atlas", Role: "viewer", InvitedBy: "m-user-ethan"}
	if err := CreateInvitation(db, invitation); err != nil {
		t.Fatal(err)
	}
	if err := UpdateInvitationStatus(db, "invite-1", "accepted", "user-parker", "2026-01-01T03:00:00Z"); err != nil {
		t.Fatal(err)
	}
	invitation, err = GetInvitationByToken(db, "review-invitation")
	if err != nil || invitation.Status != "accepted" || invitation.AcceptedBy != "user-parker" {
		t.Fatalf("invitation: %+v %v", invitation, err)
	}

	export := domain.ExportJob{ID: "job-export", WorkspaceID: "ws-atlas", DocumentID: "doc-1", RequestedBy: "m-user-ethan", Format: "txt", ProfileName: "portable", ProfileID: "profile-1", OutputName: "partner.txt", Parameters: map[string]any{"section": "summary"}, Status: "completed", CreatedAt: "2026-01-01T00:00:00Z"}
	if err := CreateExportJob(db, export); err != nil {
		t.Fatal(err)
	}
	share := domain.ShareGrant{ID: "share-1", Token: "partner-review", SourceJobID: "job-export", WorkspaceID: "ws-atlas", AllowClone: true, CreatedBy: "m-user-ethan"}
	if err := CreateShareGrant(db, share); err != nil {
		t.Fatal(err)
	}
	share, err = GetShareGrantByToken(db, "partner-review")
	if err != nil || !share.AllowClone || share.SourceJobID != "job-export" {
		t.Fatalf("share: %+v %v", share, err)
	}

	batch := domain.ImportBatch{ID: "batch-1", WorkspaceID: "ws-atlas", ArchiveName: "partner.zip", SubmittedBy: "m-user-ethan", ImportKind: "templates", StagingKey: "uploads/partner.zip", Manifest: map[string]any{"package_id": "package-1"}, Status: "queued", CreatedAt: "2026-01-01T00:00:00Z"}
	if err := CreateImportBatch(db, batch); err != nil {
		t.Fatal(err)
	}
	if err := UpdateImportBatchResult(db, "batch-1", "completed", "2026-01-01T04:00:00Z", ""); err != nil {
		t.Fatal(err)
	}
	batch, err = GetImportBatch(db, "batch-1")
	if err != nil || batch.Manifest["package_id"] != "package-1" || batch.Status != "completed" {
		t.Fatalf("import: %+v %v", batch, err)
	}

	probe := domain.ProbeRun{ID: "probe-1", IntegrationID: "int-1", JobID: "job-probe", WorkspaceID: "ws-atlas", RequestedBy: "m-user-ethan", ProbeMode: "summary", TargetURL: "http://127.0.0.1/health", Status: "queued", CreatedAt: "2026-01-01T00:00:00Z", StartedAt: "2026-01-01T00:00:01Z"}
	if err := CreateProbeRun(db, probe); err != nil {
		t.Fatal(err)
	}
	if err := UpdateProbeRunResult(db, "probe-1", "completed", "partner service healthy", "tmp/probe-1.txt", 200, "2026-01-01T05:00:00Z"); err != nil {
		t.Fatal(err)
	}
	probes, err := ListProbeRunsForIntegration(db, "ws-atlas", "int-1")
	if err != nil || len(probes) != 1 || probes[0].JobID != "job-probe" || probes[0].ResponseStatus != 200 {
		t.Fatalf("probes: %+v %v", probes, err)
	}
}

func TestTransactionalExportCreation(t *testing.T) {
	db := openFoundationDB(t)
	addWorkspaceAndMember(t, db)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if err := CreateExportJobTx(tx, domain.ExportJob{ID: "job-tx", WorkspaceID: "ws-atlas", RequestedBy: "m-user-ethan", Status: "queued", CreatedAt: "2026-01-01T00:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	if err := CreateProcessingJobTx(tx, domain.ProcessingJob{ID: "job-tx", WorkspaceID: "ws-atlas", Kind: domain.JobKindExportArchive}); err != nil {
		t.Fatal(err)
	}
	if err := CreateOutboxItemTx(tx, domain.OutboxItem{JobID: "job-tx"}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := GetExportJob(db, "job-tx"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("rolled back export error = %v", err)
	}
	if _, err := GetProcessingJob(db, "job-tx"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("rolled back job error = %v", err)
	}
}
