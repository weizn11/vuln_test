package seed

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/store"
)

func TestSeedBaselineBusinessData(t *testing.T) {
	root := t.TempDir()
	cfg := config.Default()
	cfg.DataRoot = root
	cfg.DBPath = filepath.Join(root, "app.db")
	cfg.UploadsDir = filepath.Join(root, "uploads")
	cfg.StorageDir = filepath.Join(root, "storage")
	cfg.ExportsDir = filepath.Join(root, "exports")
	cfg.TmpDir = filepath.Join(root, "tmp")
	cfg.RunNonce = "run-20261204"
	cfg.NorthstarRuntimeSecret = "northstar-runtime-value"

	db, err := store.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := SeedBaseline(db, cfg); err != nil {
		t.Fatal(err)
	}
	if err := SeedRuntimeFixtures(db, cfg); err != nil {
		t.Fatal(err)
	}

	for table, want := range map[string]int{"workspaces": 3, "users": 7, "memberships": 8, "attachments": 3} {
		var got int
		if err := db.QueryRow(`select count(*) from ` + table).Scan(&got); err != nil || got != want {
			t.Fatalf("%s count = %d, want %d: %v", table, got, want, err)
		}
	}

	mayaCedar, err := store.MembershipForWorkspace(db, "user-maya", "cedar-ops")
	if err != nil || mayaCedar.Role != "owner" {
		t.Fatalf("Maya Cedar membership: %+v %v", mayaCedar, err)
	}
	mayaAtlas, err := store.MembershipForWorkspace(db, "user-maya", "atlas-research")
	if err != nil || mayaAtlas.Role != "viewer" {
		t.Fatalf("Maya Atlas membership: %+v %v", mayaAtlas, err)
	}
	_, _, workspace, err := store.LookupUserByEmail(db, "maya@cedar.local")
	if err != nil || workspace.Slug != "cedar-ops" {
		t.Fatalf("Maya primary workspace: %+v %v", workspace, err)
	}
	parker, err := store.MembershipForWorkspace(db, "user-parker", "cedar-ops")
	if err != nil || parker.Role != "viewer" {
		t.Fatalf("Parker membership: %+v %v", parker, err)
	}
	if _, err := store.MembershipForWorkspace(db, "user-parker", "atlas-research"); err != sql.ErrNoRows {
		t.Fatalf("Parker Atlas membership error = %v", err)
	}
	ethan, err := store.MembershipForWorkspace(db, "user-ethan", "atlas-research")
	if err != nil || ethan.Role != "editor" {
		t.Fatalf("Ethan membership: %+v %v", ethan, err)
	}

	document, err := store.GetDocument(db, "northstar-studio", "doc-northstar-1")
	if err != nil || !strings.Contains(document.BodySource, "run-20261204-northstar-private") || document.Visibility != "private" {
		t.Fatalf("Northstar document: %+v %v", document, err)
	}
	if _, err := store.GetDocument(db, "atlas-research", "doc-atlas-shared-slug"); err != nil {
		t.Fatal(err)
	}
	attachment, err := store.GetAttachmentByID(db, "att-northstar-seeded-1")
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(cfg.DataRoot, attachment.StorageKey))
	if err != nil || string(content) != "run-20261204-northstar-attachment" {
		t.Fatalf("Northstar attachment = %q: %v", content, err)
	}

	integration, err := store.GetIntegrationByID(db, "int-northstar-1")
	if err != nil || integration.SharedSecret != cfg.NorthstarRuntimeSecret || integration.SecretRef == "" {
		t.Fatalf("Northstar integration: %+v %v", integration, err)
	}
	profiles, err := store.ListExportProfiles(db, "ws-atlas")
	if err != nil {
		t.Fatal(err)
	}
	profileNames := map[string]bool{}
	for _, profile := range profiles {
		profileNames[profile.Name] = true
		if !strings.HasPrefix(profile.CommandTemplate, "/usr/bin/printf") {
			t.Fatalf("profile renderer = %q", profile.CommandTemplate)
		}
	}
	if !profileNames["portable"] || !profileNames["archive-cover"] {
		t.Fatalf("profile names: %+v", profileNames)
	}
	job, err := store.GetProcessingJob(db, "job-atlas-shared")
	if err != nil || job.Kind != "export.render" || job.Status != "completed" {
		t.Fatalf("processing job: %+v %v", job, err)
	}
	artifacts, err := store.ListArtifactsByJob(db, "job-atlas-shared")
	if err != nil || len(artifacts) != 1 || artifacts[0].Name != "weekly-brief.txt" {
		t.Fatalf("artifacts: %+v %v", artifacts, err)
	}
}
