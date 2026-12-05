package comments

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

type commentFixture struct {
	db      *sql.DB
	service *Service
}

func newCommentFixture(t *testing.T) commentFixture {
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
		('ws-other', 'other', 'Other', 'active', '2026-01-01T00:00:00Z');
		insert into users (id, email, password_hash, display_name, status) values
		('user-editor', 'editor@example.local', 'hash', 'Editor', 'active');
	`); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateMembership(db, domain.Membership{ID: "member-editor", WorkspaceID: "ws-product", UserID: "user-editor", Role: "editor"}); err != nil {
		t.Fatal(err)
	}
	for _, item := range []domain.Document{
		{ID: "doc-guide", WorkspaceID: "ws-product", Slug: "guide", Title: "Guide", BodySource: "Guide body", OwnerMembershipID: "member-editor", Visibility: "workspace"},
		{ID: "doc-handbook", WorkspaceID: "ws-product", Slug: "handbook", Title: "Handbook", BodySource: "Handbook body", OwnerMembershipID: "member-editor", Visibility: "workspace"},
	} {
		if err := store.CreateDocument(db, item); err != nil {
			t.Fatal(err)
		}
	}
	return commentFixture{db: db, service: NewService(db)}
}

func TestCreateListAndResolveComments(t *testing.T) {
	f := newCommentFixture(t)
	root, err := f.service.Create("product", "doc-guide", "member-editor", "Please review this section.", "")
	if err != nil {
		t.Fatal(err)
	}
	if root.Status != StatusOpen || root.ParentID != "" || root.DocumentID != "doc-guide" || root.AuthorMembershipID != "member-editor" {
		t.Fatalf("unexpected root comment: %+v", root)
	}
	reply, err := f.service.Create("product", "doc-guide", "member-editor", "I have updated the draft.", root.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reply.ParentID != root.ID {
		t.Fatalf("reply parent = %q, want %q", reply.ParentID, root.ID)
	}
	items, err := f.service.List("product", "doc-guide")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("comment count = %d, want 2", len(items))
	}
	seen := map[string]Comment{}
	for _, item := range items {
		seen[item.ID] = item
	}
	if seen[root.ID].Body != root.Body || seen[reply.ID].ParentID != root.ID {
		t.Fatalf("unexpected listed comments: %+v", items)
	}
	resolved, err := f.service.Resolve("product", root.ID)
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Status != StatusResolved || resolved.Body != root.Body {
		t.Fatalf("unexpected resolved comment: %+v", resolved)
	}
	if _, err := f.service.Resolve("product", root.ID); !errors.Is(err, ErrAlreadyResolved) {
		t.Fatalf("second resolve error = %v, want ErrAlreadyResolved", err)
	}
	if _, err := f.service.Create("product", "doc-guide", "member-editor", "Another reply", root.ID); !errors.Is(err, ErrInvalidParent) {
		t.Fatalf("reply to resolved parent error = %v, want ErrInvalidParent", err)
	}
}

func TestCommentValidationAndDocumentOwnership(t *testing.T) {
	f := newCommentFixture(t)
	for _, body := range []string{"", "   ", strings.Repeat("x", MaxBodyLength+1), strings.Repeat("界", MaxBodyLength+1)} {
		if _, err := f.service.Create("product", "doc-guide", "member-editor", body, ""); !errors.Is(err, ErrInvalidBody) {
			t.Fatalf("body length %d error = %v, want ErrInvalidBody", len(body), err)
		}
	}
	valid, err := f.service.Create("product", "doc-guide", "member-editor", strings.Repeat("界", MaxBodyLength), "")
	if err != nil || valid.Body != strings.Repeat("界", MaxBodyLength) {
		t.Fatalf("maximum length comment: %+v %v", valid, err)
	}
	for _, parentID := range []string{"missing-comment", valid.ID} {
		documentID := "doc-guide"
		if parentID == valid.ID {
			documentID = "doc-handbook"
		}
		if _, err := f.service.Create("product", documentID, "member-editor", "Reply", parentID); !errors.Is(err, ErrInvalidParent) {
			t.Fatalf("parent %q on document %q error = %v, want ErrInvalidParent", parentID, documentID, err)
		}
	}
	if _, err := f.service.Create("other", "doc-guide", "member-editor", "Wrong workspace", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-workspace create error = %v, want ErrNotFound", err)
	}
	if _, err := f.service.List("other", "doc-guide"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-workspace list error = %v, want ErrNotFound", err)
	}
	if _, err := f.service.Resolve("other", valid.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-workspace resolve error = %v, want ErrNotFound", err)
	}
	items, err := f.service.List("product", "doc-handbook")
	if err != nil || len(items) != 0 {
		t.Fatalf("empty document comments = %+v, %v", items, err)
	}
}
