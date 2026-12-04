package jobs

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
)

func TestRunExportPersistsCompletedArtifact(t *testing.T) {
	fixture := newProcessorFixture(t)
	doc := fixture.addDocument(t, "doc-1", "weekly-brief", "Weekly Brief", "A normal weekly summary")
	export := NewExportJob("ws-test", doc.ID, "m-test", "txt", "portable", map[string]any{"output_name": "weekly.txt"})
	if err := store.CreateExportJob(fixture.db, export); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateProcessingJob(fixture.db, domain.ProcessingJob{
		ID: export.ID, WorkspaceID: export.WorkspaceID, RequestedBy: export.RequestedBy, Kind: domain.JobKindExportRender,
		Payload: testPayload(t, DocumentExportPayload{DocumentID: doc.ID, Format: "txt", ProfileName: "portable", OutputName: "weekly.txt"}),
		Status:  "queued", CreatedAt: storeNow(), UpdatedAt: storeNow(),
	}); err != nil {
		t.Fatal(err)
	}
	response, err := RunExport(context.Background(), fixture.db, fixture.cfg, &processingv1.RunExportRequest{
		WorkspaceSlug: "test-workspace", JobId: export.ID, DocumentId: doc.ID, Format: "txt", ProfileName: "portable",
		Parameters: map[string]string{"output_name": "weekly.txt"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetStatus() != "completed" {
		t.Fatalf("got export status %q", response.GetStatus())
	}
	job, err := store.GetProcessingJob(fixture.db, export.ID)
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != "completed" || job.Attempts != 1 || job.ResultKey == "" {
		t.Fatalf("unexpected processing result: %+v", job)
	}
	artifact, content := fixture.artifactContent(t, export.ID)
	if artifact.Name != "weekly.txt" || artifact.SizeBytes == 0 || artifact.Checksum == "" {
		t.Fatalf("unexpected artifact metadata: %+v", artifact)
	}
	text := string(content)
	if !strings.Contains(text, "Weekly Brief") || !strings.Contains(text, "A normal weekly summary") || !strings.Contains(text, "output_name=weekly.txt") {
		t.Fatalf("unexpected export content: %q", text)
	}
	if _, err := store.GetExportArtifactByJob(fixture.db, export.ID); err != nil {
		t.Fatal(err)
	}
}

func TestRunExportSupportsLegacyJobRecord(t *testing.T) {
	fixture := newProcessorFixture(t)
	doc := fixture.addDocument(t, "doc-1", "weekly-brief", "Weekly Brief", "Legacy compatibility summary")
	export := NewExportJob("ws-test", doc.ID, "m-test", "txt", "portable", map[string]any{"output_name": "stored.txt"})
	if err := store.CreateExportJob(fixture.db, export); err != nil {
		t.Fatal(err)
	}
	response, err := RunExport(context.Background(), fixture.db, fixture.cfg, &processingv1.RunExportRequest{
		WorkspaceSlug: "test-workspace", JobId: export.ID, DocumentId: doc.ID, Format: "txt", ProfileName: "portable",
		Parameters: map[string]string{"output_name": "current.txt"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetStatus() != "completed" {
		t.Fatalf("got export status %q", response.GetStatus())
	}
	artifact, content := fixture.artifactContent(t, export.ID)
	if artifact.Name != "current.txt" || !strings.Contains(string(content), "output_name=current.txt") {
		t.Fatalf("unexpected current output: %+v %q", artifact, content)
	}
}

func TestProcessorRendersDocumentProfiles(t *testing.T) {
	for _, kind := range []string{domain.JobKindExportArchive, legacyDocumentExportKind} {
		t.Run(kind, func(t *testing.T) {
			fixture := newProcessorFixture(t)
			doc := fixture.addDocument(t, "doc-1", "weekly-brief", "Weekly Brief", "A normal weekly summary")
			if err := store.CreateExportProfile(fixture.db, domain.ExportProfile{
				ID: "profile-archive", WorkspaceID: "ws-test", Name: "archive-cover", Format: "zip",
				CommandTemplate: `/usr/bin/printf 'title=%s\noutput=%s\n' "{{.Title}}" "{{.OutputName}}"`,
				Settings:        map[string]any{"include_cover": true}, Status: "active", CreatedAt: storeNow(), UpdatedAt: storeNow(),
			}); err != nil {
				t.Fatal(err)
			}
			payload := DocumentExportPayload{DocumentID: doc.ID, Format: "zip", ProfileName: "archive-cover", OutputName: "weekly.zip"}
			job := queuedJob("job-"+strings.ReplaceAll(kind, ".", "-"), kind, testPayload(t, payload))
			completed := fixture.runJob(t, job, doc.ID, true)
			if completed.Status != "completed" {
				t.Fatalf("unexpected job result: %+v", completed)
			}
			_, content := fixture.artifactContent(t, job.ID)
			if !strings.Contains(string(content), "title=Weekly Brief") || !strings.Contains(string(content), "output=weekly.zip") {
				t.Fatalf("unexpected rendered content: %q", content)
			}
		})
	}
}

func TestProcessorUsesDocumentArgumentsForPortableProfile(t *testing.T) {
	fixture := newProcessorFixture(t)
	doc := fixture.addDocument(t, "doc-1", "weekly-brief", "Weekly $Brief", "Normal * summary")
	payload := DocumentExportPayload{DocumentID: doc.ID, Format: "txt", ProfileName: "portable", OutputName: "weekly.txt"}
	job := queuedJob("job-portable", domain.JobKindExportArchive, testPayload(t, payload))
	completed := fixture.runJob(t, job, doc.ID, true)
	if completed.Status != "completed" {
		t.Fatalf("unexpected job result: %+v", completed)
	}
	_, content := fixture.artifactContent(t, job.ID)
	if !strings.Contains(string(content), "Weekly $Brief") || !strings.Contains(string(content), "Normal * summary") {
		t.Fatalf("unexpected portable content: %q", content)
	}
}

func TestProcessorGeneratesSavedReportCSV(t *testing.T) {
	for _, kind := range []string{domain.JobKindReportRender, legacyReportExportKind} {
		t.Run(kind, func(t *testing.T) {
			fixture := newProcessorFixture(t)
			matching := fixture.addDocument(t, "doc-1", "weekly-brief", "Weekly Brief", "Published summary")
			fixture.addDocument(t, "doc-2", "field-notes", "Field Notes", "Separate notes")
			report := domain.SavedReport{
				ID: "report-1", WorkspaceID: "ws-test", Name: "Weekly review", CreatedBy: "m-test",
				Filters: []domain.ReportFilter{{Field: "title", Operator: "contains", Value: "Weekly"}},
				Filter:  map[string]any{"filters": []any{map[string]any{"field": "title", "operator": "contains", "value": "Weekly"}}},
				Format:  "csv", Status: "active", CreatedAt: storeNow(), UpdatedAt: storeNow(),
			}
			if err := store.CreateSavedReport(fixture.db, report); err != nil {
				t.Fatal(err)
			}
			payload := ReportExportPayload{ReportID: report.ID, Format: "csv", ProfileName: "portable", OutputName: "weekly.csv"}
			job := queuedJob("job-"+strings.ReplaceAll(kind, ".", "-"), kind, testPayload(t, payload))
			completed := fixture.runJob(t, job, "", true)
			if completed.Status != "completed" {
				t.Fatalf("unexpected job result: %+v", completed)
			}
			_, content := fixture.artifactContent(t, job.ID)
			rows, err := csv.NewReader(strings.NewReader(string(content))).ReadAll()
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != 2 || rows[1][0] != matching.ID || rows[1][4] != "Weekly Brief" {
				t.Fatalf("unexpected report rows: %+v", rows)
			}
		})
	}
}

func TestProcessorCopiesSharedExport(t *testing.T) {
	fixture := newProcessorFixture(t)
	doc := fixture.addDocument(t, "doc-1", "weekly-brief", "Weekly Brief", "Shared summary")
	sourceContent := []byte("Weekly Brief\nShared summary\n")
	sourceKey := filepath.Join("exports", "source.txt")
	if err := os.MkdirAll(filepath.Dir(filepath.Join(fixture.cfg.DataRoot, sourceKey)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fixture.cfg.DataRoot, sourceKey), sourceContent, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateExportJob(fixture.db, domain.ExportJob{
		ID: "job-source", WorkspaceID: "ws-test", DocumentID: doc.ID, RequestedBy: "m-test", Format: "txt",
		ProfileName: "portable", OutputName: "source.txt", Parameters: map[string]any{}, Status: "completed", ResultKey: sourceKey,
		CreatedAt: storeNow(), UpdatedAt: storeNow(), FinishedAt: storeNow(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateArtifact(fixture.db, domain.Artifact{
		ID: "artifact-source", JobID: "job-source", WorkspaceID: "ws-test", Name: "source.txt", Kind: "export",
		StorageKey: sourceKey, ContentType: "text/plain; charset=utf-8", SizeBytes: int64(len(sourceContent)), CreatedAt: storeNow(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateShareGrant(fixture.db, domain.ShareGrant{
		ID: "share-1", Token: "shared-weekly", SourceJobID: "job-source", WorkspaceID: "ws-test", Status: "active", AllowClone: true,
		CreatedBy: "m-test", CreatedAt: storeNow(), ExpiresAt: time.Now().UTC().Add(time.Hour).Format(time.RFC3339),
	}); err != nil {
		t.Fatal(err)
	}
	payload := ExportClonePayload{ShareGrantID: "share-1", SourceJobID: "job-source", Format: "txt", ProfileName: "portable", OutputName: "copy.txt"}
	job := queuedJob("job-copy", domain.JobKindExportClone, testPayload(t, payload))
	completed := fixture.runJob(t, job, "", true)
	if completed.Status != "completed" {
		t.Fatalf("unexpected job result: %+v", completed)
	}
	_, content := fixture.artifactContent(t, job.ID)
	if string(content) != string(sourceContent) {
		t.Fatalf("got cloned content %q", content)
	}
}

func TestProcessorPublishesTemplatePackage(t *testing.T) {
	fixture := newProcessorFixture(t)
	packageKey := filepath.Join("storage", "packages", "brief")
	packageRoot := filepath.Join(fixture.cfg.DataRoot, packageKey)
	if err := os.MkdirAll(packageRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packageRoot, "index.tmpl"), []byte("Package {{.Package.name}} release {{.Release}}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateTemplatePackage(fixture.db, domain.TemplatePackage{
		ID: "package-1", WorkspaceID: "ws-test", Name: "Brief",
		Manifest: map[string]any{"name": "Brief", "entrypoint": "index.tmpl"}, StorageKey: packageKey,
		Status: "draft", CreatedBy: "m-test", CreatedAt: storeNow(), UpdatedAt: storeNow(),
	}); err != nil {
		t.Fatal(err)
	}
	payload := TemplatePublishPayload{PackageID: "package-1", ReleaseName: "spring-release"}
	job := queuedJob("job-publish", domain.JobKindTemplatePublish, testPayload(t, payload))
	completed := fixture.runJob(t, job, "", false)
	if completed.Status != "completed" {
		t.Fatalf("unexpected job result: %+v", completed)
	}
	_, content := fixture.artifactContent(t, job.ID)
	if !strings.Contains(string(content), "Package Brief release spring-release") {
		t.Fatalf("unexpected published content: %q", content)
	}
	pkg, err := store.GetTemplatePackageForWorkspace(fixture.db, "ws-test", "package-1")
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Status != "published" {
		t.Fatalf("got package status %q", pkg.Status)
	}
}

func TestProcessorRunsScheduledIntegrationProbe(t *testing.T) {
	fixture := newProcessorFixture(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("scheduled check healthy"))
	}))
	defer server.Close()
	if err := store.CreateIntegration(fixture.db, domain.IntegrationEndpoint{
		ID: "integration-1", WorkspaceID: "ws-test", Kind: "fetcher", DisplayName: "Scheduled callback",
		TargetURL: server.URL + "/health", AllowOrigin: server.URL, ProbeMode: "summary", Status: "active",
	}); err != nil {
		t.Fatal(err)
	}
	payload := IntegrationProbePayload{IntegrationID: "integration-1", ProbeMode: "summary", Scheduled: true}
	job := queuedJob("job-integration", domain.JobKindIntegrationProbe, testPayload(t, payload))
	completed := fixture.runJob(t, job, "", false)
	if completed.Status != "completed" {
		t.Fatalf("unexpected job result: %+v", completed)
	}
	probeID, _ := completed.Result["probe_id"].(string)
	if probeID == "" || completed.Result["result_summary"] != "scheduled check healthy" {
		t.Fatalf("unexpected probe result: %+v", completed.Result)
	}
	probe, err := store.GetProbeRun(fixture.db, probeID)
	if err != nil {
		t.Fatal(err)
	}
	if probe.JobID != job.ID || probe.ResponseStatus != http.StatusOK {
		t.Fatalf("unexpected stored probe: %+v", probe)
	}
}

func TestProcessorAppliesPersistedImport(t *testing.T) {
	fixture := newProcessorFixture(t)
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	entry, err := writer.Create("notes.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("imported notes")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	stagingKey := filepath.Join("uploads", "batch-1", "input.zip")
	if err := os.MkdirAll(filepath.Dir(filepath.Join(fixture.cfg.DataRoot, stagingKey)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fixture.cfg.DataRoot, stagingKey), archive.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateImportBatch(fixture.db, domain.ImportBatch{
		ID: "batch-1", WorkspaceID: "ws-test", ArchiveName: "notes.zip", SubmittedBy: "m-test",
		ImportKind: "documents", StagingKey: stagingKey, Manifest: map[string]any{}, Status: "queued", CreatedAt: storeNow(),
	}); err != nil {
		t.Fatal(err)
	}
	payload := ImportProcessPayload{BatchID: "batch-1", ImportKind: "documents", StagingKey: stagingKey}
	job := queuedJob("job-import", domain.JobKindImportProcess, testPayload(t, payload))
	completed := fixture.runJob(t, job, "", false)
	if completed.Status != "completed" {
		t.Fatalf("unexpected job result: %+v", completed)
	}
	content, err := os.ReadFile(filepath.Join(fixture.cfg.UploadsDir, "batch-1", "notes.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "imported notes" {
		t.Fatalf("got imported content %q", content)
	}
}

func TestDispatchChecksPersistedWorkspace(t *testing.T) {
	fixture := newProcessorFixture(t)
	if _, err := fixture.db.Exec(`insert into workspaces (id, slug, name, status, created_at) values ('ws-other', 'other-workspace', 'Other Workspace', 'active', ?)`, storeNow()); err != nil {
		t.Fatal(err)
	}
	payload := IntegrationProbePayload{IntegrationID: "integration-1", ProbeMode: "summary", Scheduled: true}
	job := queuedJob("job-probe", domain.JobKindIntegrationProbe, testPayload(t, payload))
	if err := store.CreateProcessingJob(fixture.db, job); err != nil {
		t.Fatal(err)
	}
	processor := NewProcessor(fixture.cfg, fixture.db)
	if err := processor.DispatchJob(context.Background(), job.ID, "other-workspace"); err == nil {
		t.Fatal("expected workspace mismatch to be rejected")
	}
	stored, err := store.GetProcessingJob(fixture.db, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != "queued" {
		t.Fatalf("got job status %q", stored.Status)
	}
}
