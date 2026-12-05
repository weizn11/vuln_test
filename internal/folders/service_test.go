package folders

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/weizn11/atlas-local-docs/internal/store"
)

type folderFixture struct {
	db      *sql.DB
	service *Service
}

func newFolderFixture(t *testing.T) folderFixture {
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
	return folderFixture{db: db, service: NewService(db)}
}

func TestCreateAndListFolders(t *testing.T) {
	f := newFolderFixture(t)
	root, err := f.service.Create("product", "member-editor", "  Product guides  ", "guides", "")
	if err != nil {
		t.Fatal(err)
	}
	if root.ParentID != "" || root.Name != "Product guides" || root.Slug != "guides" || root.WorkspaceID != "ws-product" || root.CreatedBy != "member-editor" {
		t.Fatalf("unexpected root folder: %+v", root)
	}
	child, err := f.service.Create("product", "member-editor", "Partner guides", "guides", root.ID)
	if err != nil {
		t.Fatal(err)
	}
	if child.ParentID != root.ID {
		t.Fatalf("child parent = %q, want %q", child.ParentID, root.ID)
	}
	if _, err := f.service.Create("product", "member-editor", "Duplicate", "guides", ""); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate root slug error = %v, want ErrConflict", err)
	}
	items, err := f.service.List("product")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("folder count = %d, want 2", len(items))
	}
	seen := map[string]Folder{}
	for _, item := range items {
		seen[item.ID] = item
	}
	if seen[root.ID].Slug != "guides" || seen[child.ID].ParentID != root.ID {
		t.Fatalf("unexpected folder list: %+v", items)
	}
}

func TestFolderValidationAndWorkspaceOwnership(t *testing.T) {
	f := newFolderFixture(t)
	for _, name := range []string{"", "   ", strings.Repeat("n", MaxNameLength+1), strings.Repeat("界", MaxNameLength+1)} {
		if _, err := f.service.Create("product", "member-editor", name, "valid-slug", ""); !errors.Is(err, ErrInvalidName) {
			t.Fatalf("name length %d error = %v, want ErrInvalidName", len(name), err)
		}
	}
	for _, slug := range []string{"", "Uppercase", "under_score", "has space", "has/slash", "界", strings.Repeat("a", MaxSlugLength+1)} {
		if _, err := f.service.Create("product", "member-editor", "Valid name", slug, ""); !errors.Is(err, ErrInvalidSlug) {
			t.Fatalf("slug %q error = %v, want ErrInvalidSlug", slug, err)
		}
	}
	valid, err := f.service.Create("product", "member-editor", strings.Repeat("界", MaxNameLength), strings.Repeat("a", MaxSlugLength), "")
	if err != nil || valid.Name != strings.Repeat("界", MaxNameLength) {
		t.Fatalf("maximum length folder: %+v %v", valid, err)
	}
	otherRoot, err := f.service.Create("other", "member-editor", "Other root", "other-root", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Create("product", "member-editor", "Invalid child", "invalid-child", otherRoot.ID); !errors.Is(err, ErrInvalidParent) {
		t.Fatalf("cross-workspace parent error = %v, want ErrInvalidParent", err)
	}
	if _, err := f.service.Create("product", "member-editor", "Missing parent", "missing-parent", "missing-folder"); !errors.Is(err, ErrInvalidParent) {
		t.Fatalf("missing parent error = %v, want ErrInvalidParent", err)
	}
	if _, err := f.service.Create("missing", "member-editor", "Folder", "folder", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing workspace create error = %v, want ErrNotFound", err)
	}
	if _, err := f.service.List("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing workspace list error = %v, want ErrNotFound", err)
	}
}
