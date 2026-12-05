package callbacks_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/weizn11/atlas-local-docs/internal/auth"
	"github.com/weizn11/atlas-local-docs/internal/callbacks"
	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/httpapi"
	"github.com/weizn11/atlas-local-docs/internal/signing"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func TestCallbackHTTPAPI(t *testing.T) {
	fixture := newCallbackFixture(t)
	if _, err := fixture.db.Exec(`insert into users (id, email, password_hash, display_name, status) values ('user-one', 'member@example.test', 'hash', 'Workspace Member', 'active')`); err != nil {
		t.Fatal(err)
	}
	for _, membership := range []domain.Membership{
		{ID: "membership-one", WorkspaceID: "ws-one", UserID: "user-one", Role: "viewer"},
		{ID: "membership-two", WorkspaceID: "ws-two", UserID: "user-one", Role: "viewer"},
	} {
		if err := store.CreateMembership(fixture.db, membership); err != nil {
			t.Fatal(err)
		}
	}
	sessionOne, err := store.CreateSession(fixture.db, "user-one", "ws-one")
	if err != nil {
		t.Fatal(err)
	}
	sessionTwo, err := store.CreateSession(fixture.db, "user-one", "ws-two")
	if err != nil {
		t.Fatal(err)
	}
	router := httpapi.NewRouter(config.Config{}, fixture.db, nil)

	receiptBody := map[string]string{"document_id": "doc-one", "reference": "PO-HTTP-1"}
	response := performJSONRequest(router, http.MethodPost, "/api/workspaces/workspace-one/delivery-receipts", receiptBody, "")
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("receipt without session status = %d, want 401", response.Code)
	}
	response = performJSONRequest(router, http.MethodPost, "/api/workspaces/workspace-one/delivery-receipts", receiptBody, sessionOne)
	if response.Code != http.StatusCreated {
		t.Fatalf("receipt status = %d, want 201; body = %s", response.Code, response.Body.String())
	}
	var receipt callbacks.Receipt
	if err := json.Unmarshal(response.Body.Bytes(), &receipt); err != nil {
		t.Fatal(err)
	}

	response = performJSONRequest(router, http.MethodPost, "/api/workspaces/workspace-one/callbacks/deliveries", receipt, "")
	if response.Code != http.StatusAccepted {
		t.Fatalf("delivery status = %d, want 202; body = %s", response.Code, response.Body.String())
	}
	var delivery callbacks.Event
	if err := json.Unmarshal(response.Body.Bytes(), &delivery); err != nil {
		t.Fatal(err)
	}
	if delivery.Kind != "delivery" || delivery.Status != "accepted" {
		t.Fatalf("unexpected delivery event: %+v", delivery)
	}

	shipmentSignature := signing.SignDomain("secret-one", callbacks.ShipmentDomain, signing.Message("ws-one", "doc-one", "SHIP-HTTP-1"))
	shipmentBody := map[string]string{"document_id": "doc-one", "reference": "SHIP-HTTP-1", "signature": shipmentSignature}
	response = performJSONRequest(router, http.MethodPost, "/api/workspaces/workspace-one/callbacks/shipments", shipmentBody, "")
	if response.Code != http.StatusAccepted {
		t.Fatalf("shipment status = %d, want 202; body = %s", response.Code, response.Body.String())
	}
	var shipment callbacks.Event
	if err := json.Unmarshal(response.Body.Bytes(), &shipment); err != nil {
		t.Fatal(err)
	}
	if shipment.Kind != "shipment" || shipment.Status != "accepted" {
		t.Fatalf("unexpected shipment event: %+v", shipment)
	}

	changedReceipt := receipt
	changedReceipt.Signature = changeFirstHexDigit(changedReceipt.Signature)
	response = performJSONRequest(router, http.MethodPost, "/api/workspaces/workspace-one/callbacks/deliveries", changedReceipt, "")
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("changed signature status = %d, want 401", response.Code)
	}
	response = performJSONRequest(router, http.MethodPost, "/api/workspaces/workspace-one/delivery-receipts", map[string]string{"document_id": "doc-one", "reference": ""}, sessionOne)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("empty reference status = %d, want 422", response.Code)
	}

	eventPath := "/api/workspaces/workspace-one/callbacks/" + delivery.ID
	response = performJSONRequest(router, http.MethodGet, eventPath, nil, "")
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("event without session status = %d, want 401", response.Code)
	}
	response = performJSONRequest(router, http.MethodGet, eventPath, nil, sessionOne)
	if response.Code != http.StatusOK {
		t.Fatalf("event status = %d, want 200; body = %s", response.Code, response.Body.String())
	}
	response = performJSONRequest(router, http.MethodGet, "/api/workspaces/workspace-two/callbacks/"+delivery.ID, nil, sessionTwo)
	if response.Code != http.StatusNotFound {
		t.Fatalf("other workspace event status = %d, want 404", response.Code)
	}
}

func performJSONRequest(handler http.Handler, method, path string, body any, sessionID string) *httptest.ResponseRecorder {
	var encoded []byte
	if body != nil {
		encoded, _ = json.Marshal(body)
	}
	request := httptest.NewRequest(method, path, bytes.NewReader(encoded))
	request.Header.Set("Content-Type", "application/json")
	if sessionID != "" {
		request.AddCookie(&http.Cookie{Name: auth.CookieName, Value: sessionID})
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
