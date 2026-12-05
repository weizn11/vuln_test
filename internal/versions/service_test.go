package versions

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

type versionFixture struct {
	db      *sql.DB
	service *Service
}

func newVersionFixture(t *testing.T) versionFixture {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if err := store.Migrate(db); err != nil {
		db.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`
		insert into workspaces (id, slug, name, status, created_at) values
		('ws-product', 'product', 'Product', 'active', '2026-01-01T00:00:00Z'),
		('ws-other', 'other', 'Other', 'active', '2026-01-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	item := domain.Document{
		ID: "doc-guide", WorkspaceID: "ws-product", Slug: "guide", Title: "Product guide",
		BodySource: "Initial body", OwnerMembershipID: "member-editor", Visibility: "workspace", Version: 1,
	}
	if err := store.CreateDocument(db, item); err != nil {
		t.Fatal(err)
	}
	return versionFixture{db: db, service: NewService(db)}
}

func TestCaptureListAndGetVersions(t *testing.T) {
	f := newVersionFixture(t)
	first, err := f.service.CaptureVersion("product", "doc-guide", "member-editor")
	if err != nil {
		t.Fatal(err)
	}
	if first.Version != 1 || first.Title != "Product guide" || first.BodySource != "Initial body" || first.Visibility != "workspace" || first.CreatedBy != "member-editor" {
		t.Fatalf("unexpected first snapshot: %+v", first)
	}
	if _, err := f.service.CaptureVersion("product", "doc-guide", "member-editor"); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate capture error = %v, want ErrConflict", err)
	}
	if _, err := store.UpdateDocument(f.db, "product", "doc-guide", "Revised guide", "Revised body"); err != nil {
		t.Fatal(err)
	}
	second, err := f.service.CaptureVersion("product", "doc-guide", "member-owner")
	if err != nil {
		t.Fatal(err)
	}
	if second.Version != 2 || second.Title != "Revised guide" || second.BodySource != "Revised body" {
		t.Fatalf("unexpected second snapshot: %+v", second)
	}
	if _, err := f.db.Exec(`update documents set version = 10, title = 'Tenth guide', body_source = 'Tenth body' where id = 'doc-guide'`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.CaptureVersion("product", "doc-guide", "member-editor"); err != nil {
		t.Fatal(err)
	}
	items, err := f.service.ListVersions("product", "doc-guide")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 || items[0].Version != 1 || items[1].Version != 2 || items[2].Version != 10 {
		t.Fatalf("snapshots are not in numeric order: %+v", items)
	}
	storedFirst, err := f.service.GetVersion("product", "doc-guide", 1)
	if err != nil {
		t.Fatal(err)
	}
	if storedFirst.Title != "Product guide" || storedFirst.BodySource != "Initial body" {
		t.Fatalf("first snapshot changed after document updates: %+v", storedFirst)
	}
	storedSecond, err := f.service.GetVersion("product", "doc-guide", 2)
	if err != nil || storedSecond.ID != second.ID {
		t.Fatalf("get second snapshot = %+v, %v", storedSecond, err)
	}
	document, err := store.GetDocument(f.db, "product", "doc-guide")
	if err != nil || document.Version != 10 || document.Title != "Tenth guide" {
		t.Fatalf("capture changed current document: %+v, %v", document, err)
	}
}

func TestVersionValidationAndOwnership(t *testing.T) {
	f := newVersionFixture(t)
	if _, err := f.service.CaptureVersion("other", "doc-guide", "member-editor"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-workspace capture error = %v, want ErrNotFound", err)
	}
	if _, err := f.service.ListVersions("other", "doc-guide"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-workspace list error = %v, want ErrNotFound", err)
	}
	if _, err := f.service.GetVersion("other", "doc-guide", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-workspace get error = %v, want ErrNotFound", err)
	}
	for _, version := range []int{0, -1} {
		if _, err := f.service.GetVersion("product", "doc-guide", version); !errors.Is(err, ErrInvalidVersion) {
			t.Fatalf("version %d error = %v, want ErrInvalidVersion", version, err)
		}
	}
	if _, err := f.service.GetVersion("product", "doc-guide", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing snapshot error = %v, want ErrNotFound", err)
	}
	items, err := f.service.ListVersions("product", "doc-guide")
	if err != nil || len(items) != 0 {
		t.Fatalf("empty snapshot list = %+v, %v", items, err)
	}
}
