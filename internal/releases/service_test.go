package releases

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

type serviceFixture struct {
	db      *sql.DB
	service *Service
}

func newServiceFixture(t *testing.T) serviceFixture {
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
		insert into workspaces (id, slug, name, status, created_at)
		values ('ws-product', 'product', 'Product', 'active', '2026-01-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	return serviceFixture{db: db, service: NewService(db)}
}

func (f serviceFixture) addDocument(t *testing.T, id, slug string) domain.Document {
	t.Helper()
	item := domain.Document{
		ID: id, WorkspaceID: "ws-product", WorkspaceSlug: "product", Slug: slug,
		Title: "Product guide", BodySource: "Product guide body", OwnerMembershipID: "member-editor",
		Visibility: "workspace", Status: "draft", Version: 1,
	}
	if err := store.CreateDocument(f.db, item); err != nil {
		t.Fatal(err)
	}
	return item
}

func (f serviceFixture) approvedRequest(t *testing.T, documentID string) ReleaseRequest {
	t.Helper()
	item, err := f.service.Create("product", documentID, "member-editor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Submit("product", item.ID, "member-editor"); err != nil {
		t.Fatal(err)
	}
	item, err = f.service.Approve("product", item.ID, "member-owner")
	if err != nil {
		t.Fatal(err)
	}
	return item
}

func TestCreateSubmitApproveAndPublish(t *testing.T) {
	f := newServiceFixture(t)
	f.addDocument(t, "doc-guide", "guide")

	item, err := f.service.Create("product", "doc-guide", "member-editor")
	if err != nil {
		t.Fatal(err)
	}
	if item.Status != StatusDraft || item.DocumentID != "doc-guide" || item.DocumentVersion != 1 || item.RequestedBy != "member-editor" {
		t.Fatalf("unexpected draft approval: %+v", item)
	}
	if _, err := uuid.Parse(strings.TrimPrefix(item.ID, "rel-")); err != nil {
		t.Fatalf("approval ID is not a UUID: %q", item.ID)
	}
	assertRFC3339(t, item.CreatedAt)
	assertRFC3339(t, item.UpdatedAt)

	item, err = f.service.Submit("product", item.ID, "member-editor")
	if err != nil {
		t.Fatal(err)
	}
	if item.Status != StatusReview || item.SubmittedAt == "" {
		t.Fatalf("unexpected submitted approval: %+v", item)
	}
	assertRFC3339(t, item.SubmittedAt)

	item, err = f.service.Approve("product", item.ID, "member-owner")
	if err != nil {
		t.Fatal(err)
	}
	if item.Status != StatusApproved || item.ApprovedBy != "member-owner" || item.ApprovedAt == "" {
		t.Fatalf("unexpected approved request: %+v", item)
	}
	assertRFC3339(t, item.ApprovedAt)

	publication, err := f.service.Publish("product", "doc-guide", item.ID, "member-owner")
	if err != nil {
		t.Fatal(err)
	}
	if publication.Kind != PublicationKindLive || publication.DocumentID != item.DocumentID ||
		publication.SourceVersion != item.DocumentVersion || publication.ApprovalID != item.ID || publication.PublishedBy != "member-owner" {
		t.Fatalf("unexpected publication: %+v", publication)
	}
	if _, err := uuid.Parse(strings.TrimPrefix(publication.ID, "pub-")); err != nil {
		t.Fatalf("publication ID is not a UUID: %q", publication.ID)
	}
	assertRFC3339(t, publication.CreatedAt)

	document, err := store.GetDocument(f.db, "product", "doc-guide")
	if err != nil {
		t.Fatal(err)
	}
	if document.Status != "published" {
		t.Fatalf("document status = %q, want published", document.Status)
	}
	storedApproval, err := f.service.Get("product", item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if storedApproval.Status != StatusApproved || storedApproval.ApprovedBy != "member-owner" {
		t.Fatalf("approval changed after publication: %+v", storedApproval)
	}
}

func TestReleaseRequestRejectsInvalidTransitions(t *testing.T) {
	f := newServiceFixture(t)
	f.addDocument(t, "doc-guide", "guide")
	item, err := f.service.Create("product", "doc-guide", "member-editor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Approve("product", item.ID, "member-owner"); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("approve draft error = %v, want ErrInvalidState", err)
	}
	if _, err := f.service.Submit("product", item.ID, "member-other"); !errors.Is(err, ErrNotRequester) {
		t.Fatalf("submit by another member error = %v, want ErrNotRequester", err)
	}
	if _, err := f.service.Submit("product", item.ID, "member-editor"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Submit("product", item.ID, "member-editor"); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("second submit error = %v, want ErrInvalidState", err)
	}
	if _, err := f.service.Approve("product", item.ID, "member-editor"); !errors.Is(err, ErrSelfApproval) {
		t.Fatalf("requester approval error = %v, want ErrSelfApproval", err)
	}
	stored, err := f.service.Get("product", item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != StatusReview || stored.ApprovedBy != "" || stored.ApprovedAt != "" {
		t.Fatalf("failed approval changed request: %+v", stored)
	}
	if _, err := f.service.Approve("product", item.ID, "member-owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Approve("product", item.ID, "member-owner"); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("second approval error = %v, want ErrInvalidState", err)
	}
}

func TestPublishRequiresApprovalAndRejectsDuplicate(t *testing.T) {
	f := newServiceFixture(t)
	f.addDocument(t, "doc-guide", "guide")
	item, err := f.service.Create("product", "doc-guide", "member-editor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Submit("product", item.ID, "member-editor"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Publish("product", "doc-guide", item.ID, "member-owner"); !errors.Is(err, ErrInvalidState) {
		t.Fatalf("publish review request error = %v, want ErrInvalidState", err)
	}
	if _, err := f.service.Approve("product", item.ID, "member-owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Publish("product", "doc-guide", item.ID, "member-owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Publish("product", "doc-guide", item.ID, "member-owner"); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate publication error = %v, want ErrConflict", err)
	}
	var count int
	if err := f.db.QueryRow(`select count(*) from publications where document_id = 'doc-guide'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("publication count = %d, want 1", count)
	}
	stored, err := f.service.Get("product", item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != StatusApproved {
		t.Fatalf("approval status = %q, want approved", stored.Status)
	}
}

func TestPublishVersionValidatesDocumentAndPublishesSnapshot(t *testing.T) {
	f := newServiceFixture(t)
	f.addDocument(t, "doc-guide", "guide")
	f.addDocument(t, "doc-handbook", "handbook")
	approval := f.approvedRequest(t, "doc-guide")

	if _, err := f.service.PublishVersion("product", "doc-handbook", approval.ID, "member-owner"); !errors.Is(err, ErrDocumentMismatch) {
		t.Fatalf("document mismatch error = %v, want ErrDocumentMismatch", err)
	}
	var count int
	if err := f.db.QueryRow(`select count(*) from publications`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("publication count after mismatch = %d, want 0", count)
	}

	publication, err := f.service.PublishVersion("product", "doc-guide", approval.ID, "member-owner")
	if err != nil {
		t.Fatal(err)
	}
	if publication.Kind != PublicationKindSnapshot || publication.DocumentID != approval.DocumentID ||
		publication.SourceVersion != approval.DocumentVersion || publication.ApprovalID != approval.ID {
		t.Fatalf("unexpected snapshot: %+v", publication)
	}
	document, err := store.GetDocument(f.db, "product", "doc-guide")
	if err != nil {
		t.Fatal(err)
	}
	if document.Status != "published" {
		t.Fatalf("document status = %q, want published", document.Status)
	}
}

func TestPublishVersionValidatesCurrentVersion(t *testing.T) {
	f := newServiceFixture(t)
	document := f.addDocument(t, "doc-guide", "guide")
	approval := f.approvedRequest(t, document.ID)
	if _, err := store.UpdateDocument(f.db, "product", document.ID, document.Title, document.BodySource+"\n\nRevision"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.PublishVersion("product", document.ID, approval.ID, "member-owner"); !errors.Is(err, ErrVersionMismatch) {
		t.Fatalf("version mismatch error = %v, want ErrVersionMismatch", err)
	}
	var count int
	if err := f.db.QueryRow(`select count(*) from publications`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("publication count after version mismatch = %d, want 0", count)
	}
	stored, err := f.service.Get("product", approval.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != StatusApproved || stored.DocumentVersion != 1 {
		t.Fatalf("approval changed after version mismatch: %+v", stored)
	}
}

func assertRFC3339(t *testing.T, value string) {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("timestamp %q is not RFC3339: %v", value, err)
	}
	if value != parsed.UTC().Format(time.RFC3339) {
		t.Fatalf("timestamp %q is not in UTC RFC3339 form", value)
	}
}
