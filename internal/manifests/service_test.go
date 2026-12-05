package manifests_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/manifests"
	"github.com/weizn11/atlas-local-docs/internal/signing"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func TestSameWorkspaceSignatureVerification(t *testing.T) {
	fixture := newManifestFixture(t)
	ctx := context.Background()
	signature, err := fixture.service.CreateSignature(ctx, "workspace-one", "PARTNER-100")
	if err != nil {
		t.Fatal(err)
	}
	if signature.KeyID != "key-one" || signature.Reference != "PARTNER-100" {
		t.Fatalf("unexpected signature: %+v", signature)
	}
	message := signing.Message("ws-one", "key-one", "PARTNER-100")
	if !signing.Verify("secret-one", message, signature.Signature) {
		t.Fatal("signature does not match the canonical message")
	}
	assertVerificationCount(t, fixture.db, 0)

	verified, err := fixture.service.Verify(ctx, "workspace-one", signature.KeyID, signature.Reference, signature.Signature)
	if err != nil {
		t.Fatal(err)
	}
	assertVerified(t, verified, "ws-one", "key-one", "PARTNER-100")
	scoped, err := fixture.service.VerifyScoped(ctx, "workspace-one", signature.KeyID, signature.Reference, signature.Signature)
	if err != nil {
		t.Fatal(err)
	}
	assertVerified(t, scoped, "ws-one", "key-one", "PARTNER-100")

	items, err := fixture.service.List(ctx, "workspace-one")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("verification count = %d, want 2", len(items))
	}
	assertVerificationCount(t, fixture.db, 2)
}

func TestVerifyScopedRejectsUnknownKey(t *testing.T) {
	fixture := newManifestFixture(t)
	_, err := fixture.service.VerifyScoped(
		context.Background(), "workspace-one", "key-missing", "PARTNER-101", strings.Repeat("0", 64),
	)
	if !errors.Is(err, manifests.ErrKeyNotFound) {
		t.Fatalf("error = %v, want ErrKeyNotFound", err)
	}
	assertVerificationCount(t, fixture.db, 0)
}

func TestVerifyRejectsIncorrectSignature(t *testing.T) {
	fixture := newManifestFixture(t)
	ctx := context.Background()
	signature, err := fixture.service.CreateSignature(ctx, "workspace-one", "PARTNER-102")
	if err != nil {
		t.Fatal(err)
	}
	changed := changeFirstHexDigit(signature.Signature)
	if _, err := fixture.service.Verify(ctx, "workspace-one", signature.KeyID, signature.Reference, changed); !errors.Is(err, manifests.ErrInvalidSignature) {
		t.Fatalf("error = %v, want ErrInvalidSignature", err)
	}
	assertVerificationCount(t, fixture.db, 0)
}

func TestListReturnsOnlyRequestedWorkspace(t *testing.T) {
	fixture := newManifestFixture(t)
	ctx := context.Background()
	for _, test := range []struct {
		workspaceSlug string
		reference     string
	}{
		{workspaceSlug: "workspace-one", reference: "PARTNER-103"},
		{workspaceSlug: "workspace-two", reference: "PARTNER-104"},
	} {
		signature, err := fixture.service.CreateSignature(ctx, test.workspaceSlug, test.reference)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fixture.service.Verify(ctx, test.workspaceSlug, signature.KeyID, signature.Reference, signature.Signature); err != nil {
			t.Fatal(err)
		}
	}

	one, err := fixture.service.List(ctx, "workspace-one")
	if err != nil {
		t.Fatal(err)
	}
	if len(one) != 1 || one[0].WorkspaceID != "ws-one" || one[0].KeyID != "key-one" || one[0].Reference != "PARTNER-103" {
		t.Fatalf("unexpected workspace-one items: %+v", one)
	}
	two, err := fixture.service.List(ctx, "workspace-two")
	if err != nil {
		t.Fatal(err)
	}
	if len(two) != 1 || two[0].WorkspaceID != "ws-two" || two[0].KeyID != "key-two" || two[0].Reference != "PARTNER-104" {
		t.Fatalf("unexpected workspace-two items: %+v", two)
	}
}

func TestReferenceLengthValidation(t *testing.T) {
	fixture := newManifestFixture(t)
	ctx := context.Background()
	for _, reference := range []string{"", strings.Repeat("r", 513)} {
		if _, err := fixture.service.CreateSignature(ctx, "workspace-one", reference); !errors.Is(err, manifests.ErrInvalidInput) {
			t.Fatalf("reference length %d: error = %v, want ErrInvalidInput", len(reference), err)
		}
	}
	if _, err := fixture.service.CreateSignature(ctx, "workspace-one", strings.Repeat("r", 512)); err != nil {
		t.Fatalf("512-byte reference: %v", err)
	}
}

type manifestFixture struct {
	db      *sql.DB
	service *manifests.Service
}

func newManifestFixture(t *testing.T) manifestFixture {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	for _, workspace := range []struct {
		id   string
		slug string
	}{
		{id: "ws-one", slug: "workspace-one"},
		{id: "ws-two", slug: "workspace-two"},
	} {
		if _, err := db.Exec(`insert into workspaces (id, slug, name, status, created_at) values (?, ?, ?, 'active', ?)`, workspace.id, workspace.slug, workspace.slug, "2026-01-01T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	for _, key := range []struct {
		id          string
		workspaceID string
		material    string
	}{
		{id: "key-one", workspaceID: "ws-one", material: "secret-one"},
		{id: "key-two", workspaceID: "ws-two", material: "secret-two"},
	} {
		if _, err := db.Exec(`insert into signing_keys (id, workspace_id, key_name, key_material, active, created_at) values (?, ?, 'default', ?, 1, ?)`, key.id, key.workspaceID, key.material, "2026-01-01T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	return manifestFixture{db: db, service: manifests.NewService(db)}
}

func assertVerified(t *testing.T, item manifests.Verification, workspaceID, keyID, reference string) {
	t.Helper()
	if _, err := uuid.Parse(item.ID); err != nil {
		t.Fatalf("verification id is not a UUID: %v", err)
	}
	if item.WorkspaceID != workspaceID || item.KeyID != keyID || item.Reference != reference || item.Status != "verified" {
		t.Fatalf("unexpected verification: %+v", item)
	}
	createdAt, err := time.Parse(time.RFC3339, item.CreatedAt)
	if err != nil {
		t.Fatalf("created_at is not RFC3339: %v", err)
	}
	_, offset := createdAt.Zone()
	if offset != 0 || createdAt.Format(time.RFC3339) != item.CreatedAt {
		t.Fatalf("created_at is not canonical UTC: %q", item.CreatedAt)
	}
}

func assertVerificationCount(t *testing.T, db *sql.DB, expected int) {
	t.Helper()
	var count int
	if err := db.QueryRow(`select count(*) from manifest_verifications`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != expected {
		t.Fatalf("verification count = %d, want %d", count, expected)
	}
}

func changeFirstHexDigit(signature string) string {
	if signature == "" {
		return "0"
	}
	replacement := byte('0')
	if signature[0] == replacement {
		replacement = '1'
	}
	return string(replacement) + signature[1:]
}
