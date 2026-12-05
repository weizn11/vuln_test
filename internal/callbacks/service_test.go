package callbacks_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/callbacks"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/signing"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func TestIssueReceiptSignsCanonicalDocumentReference(t *testing.T) {
	fixture := newCallbackFixture(t)
	receipt, err := fixture.service.IssueReceipt(context.Background(), "workspace-one", "doc-one", "PO-100")
	if err != nil {
		t.Fatal(err)
	}
	if receipt.DocumentID != "doc-one" || receipt.Reference != "PO-100" {
		t.Fatalf("unexpected receipt: %+v", receipt)
	}
	message := signing.Message("ws-one", "doc-one", "PO-100")
	if !signing.Verify("secret-one", message, receipt.Signature) {
		t.Fatal("receipt signature does not match the canonical message")
	}
	assertEventCount(t, fixture.db, 0)
}

func TestAcceptDeliveryPersistsAcceptedEvent(t *testing.T) {
	fixture := newCallbackFixture(t)
	receipt, err := fixture.service.IssueReceipt(context.Background(), "workspace-one", "doc-one", "PO-101")
	if err != nil {
		t.Fatal(err)
	}
	event, err := fixture.service.AcceptDelivery(context.Background(), "workspace-one", "doc-one", "PO-101", receipt.Signature)
	if err != nil {
		t.Fatal(err)
	}
	assertAcceptedEvent(t, event, "ws-one", "doc-one", "delivery", "PO-101")
	stored, err := fixture.service.GetEvent(context.Background(), "workspace-one", event.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored != event {
		t.Fatalf("stored event = %+v, returned event = %+v", stored, event)
	}
	assertEventCount(t, fixture.db, 1)
}

func TestAcceptShipmentPersistsAcceptedEvent(t *testing.T) {
	fixture := newCallbackFixture(t)
	message := signing.Message("ws-one", "doc-one", "SHIP-200")
	signature := signing.SignDomain("secret-one", callbacks.ShipmentDomain, message)
	event, err := fixture.service.AcceptShipment(context.Background(), "workspace-one", "doc-one", "SHIP-200", signature)
	if err != nil {
		t.Fatal(err)
	}
	assertAcceptedEvent(t, event, "ws-one", "doc-one", "shipment", "SHIP-200")
	stored, err := fixture.service.GetEvent(context.Background(), "workspace-one", event.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored != event {
		t.Fatalf("stored event = %+v, returned event = %+v", stored, event)
	}
}

func TestChangedSignaturesAreRejectedWithoutEvents(t *testing.T) {
	fixture := newCallbackFixture(t)
	message := signing.Message("ws-one", "doc-one", "PO-102")
	tests := []struct {
		name      string
		signature string
		accept    func(string) error
	}{
		{
			name:      "delivery",
			signature: signing.Sign("secret-one", message),
			accept: func(signature string) error {
				_, err := fixture.service.AcceptDelivery(context.Background(), "workspace-one", "doc-one", "PO-102", signature)
				return err
			},
		},
		{
			name:      "shipment",
			signature: signing.SignDomain("secret-one", callbacks.ShipmentDomain, message),
			accept: func(signature string) error {
				_, err := fixture.service.AcceptShipment(context.Background(), "workspace-one", "doc-one", "PO-102", signature)
				return err
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.accept(changeFirstHexDigit(test.signature)); !errors.Is(err, callbacks.ErrInvalidSignature) {
				t.Fatalf("error = %v, want ErrInvalidSignature", err)
			}
		})
	}
	assertEventCount(t, fixture.db, 0)
}

func TestWorkspaceIsolation(t *testing.T) {
	fixture := newCallbackFixture(t)
	receipt, err := fixture.service.IssueReceipt(context.Background(), "workspace-one", "doc-one", "PO-103")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.service.AcceptDelivery(context.Background(), "workspace-two", "doc-two", "PO-103", receipt.Signature); !errors.Is(err, callbacks.ErrInvalidSignature) {
		t.Fatalf("cross-workspace signature error = %v, want ErrInvalidSignature", err)
	}
	if _, err := fixture.service.IssueReceipt(context.Background(), "workspace-two", "doc-one", "PO-103"); !errors.Is(err, callbacks.ErrInvalidInput) {
		t.Fatalf("document ownership error = %v, want ErrInvalidInput", err)
	}
	event, err := fixture.service.AcceptDelivery(context.Background(), "workspace-one", "doc-one", "PO-103", receipt.Signature)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.service.GetEvent(context.Background(), "workspace-two", event.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("cross-workspace event error = %v, want sql.ErrNoRows", err)
	}
	assertEventCount(t, fixture.db, 1)
}

func TestInvalidCallbackInputIsRejected(t *testing.T) {
	fixture := newCallbackFixture(t)
	for _, test := range []struct {
		name       string
		documentID string
		reference  string
	}{
		{name: "empty reference", documentID: "doc-one", reference: ""},
		{name: "long reference", documentID: "doc-one", reference: strings.Repeat("r", 257)},
		{name: "missing document", documentID: "doc-missing", reference: "PO-104"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := fixture.service.IssueReceipt(context.Background(), "workspace-one", test.documentID, test.reference); !errors.Is(err, callbacks.ErrInvalidInput) {
				t.Fatalf("error = %v, want ErrInvalidInput", err)
			}
		})
	}
	if _, err := fixture.db.Exec(`update integrations set shared_secret = '' where workspace_id = 'ws-one'`); err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.service.IssueReceipt(context.Background(), "workspace-one", "doc-one", "PO-104"); !errors.Is(err, callbacks.ErrInvalidInput) {
		t.Fatalf("empty secret error = %v, want ErrInvalidInput", err)
	}
	assertEventCount(t, fixture.db, 0)
}

type callbackFixture struct {
	db      *sql.DB
	service *callbacks.Service
}

func newCallbackFixture(t *testing.T) callbackFixture {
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
	for _, document := range []domain.Document{
		{ID: "doc-one", WorkspaceID: "ws-one", Slug: "document-one", Title: "Document One"},
		{ID: "doc-two", WorkspaceID: "ws-two", Slug: "document-two", Title: "Document Two"},
	} {
		if err := store.CreateDocument(db, document); err != nil {
			t.Fatal(err)
		}
	}
	for _, integration := range []domain.IntegrationEndpoint{
		{ID: "int-one", WorkspaceID: "ws-one", DisplayName: "Partner One", SharedSecret: "secret-one"},
		{ID: "int-two", WorkspaceID: "ws-two", DisplayName: "Partner Two", SharedSecret: "secret-two"},
	} {
		if err := store.CreateIntegration(db, integration); err != nil {
			t.Fatal(err)
		}
	}
	return callbackFixture{db: db, service: callbacks.NewService(db)}
}

func assertAcceptedEvent(t *testing.T, event callbacks.Event, workspaceID, documentID, kind, reference string) {
	t.Helper()
	if _, err := uuid.Parse(event.ID); err != nil {
		t.Fatalf("event id is not a UUID: %v", err)
	}
	if event.WorkspaceID != workspaceID || event.DocumentID != documentID || event.Kind != kind || event.Reference != reference || event.Status != "accepted" {
		t.Fatalf("unexpected event: %+v", event)
	}
	createdAt, err := time.Parse(time.RFC3339, event.CreatedAt)
	if err != nil {
		t.Fatalf("created_at is not RFC3339: %v", err)
	}
	_, offset := createdAt.Zone()
	if offset != 0 || createdAt.Format(time.RFC3339) != event.CreatedAt {
		t.Fatalf("created_at is not canonical UTC: %q", event.CreatedAt)
	}
}

func assertEventCount(t *testing.T, db *sql.DB, expected int) {
	t.Helper()
	var count int
	if err := db.QueryRow(`select count(*) from callback_events`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != expected {
		t.Fatalf("event count = %d, want %d", count, expected)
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
