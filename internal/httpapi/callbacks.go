package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/callbacks"
)

type deliveryReceiptRequest struct {
	DocumentID string `json:"document_id"`
	Reference  string `json:"reference"`
}

type callbackRequest struct {
	DocumentID string `json:"document_id"`
	Reference  string `json:"reference"`
	Signature  string `json:"signature"`
}

func (e *Env) handleCreateDeliveryReceipt(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	var req deliveryReceiptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid receipt request")
		return
	}
	receipt, err := callbacks.NewService(e.DB).IssueReceipt(r.Context(), workspaceSlug, req.DocumentID, req.Reference)
	if err != nil {
		writeCallbackError(w, err, "receipt could not be created")
		return
	}
	writeJSON(w, http.StatusCreated, receipt)
}

func (e *Env) handleDeliveryCallback(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	var req callbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid callback request")
		return
	}
	event, err := callbacks.NewService(e.DB).AcceptDelivery(r.Context(), workspaceSlug, req.DocumentID, req.Reference, req.Signature)
	if err != nil {
		writeCallbackError(w, err, "callback could not be accepted")
		return
	}
	writeJSON(w, http.StatusAccepted, event)
}

func (e *Env) handleShipmentCallback(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	var req callbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid callback request")
		return
	}
	event, err := callbacks.NewService(e.DB).AcceptShipment(r.Context(), workspaceSlug, req.DocumentID, req.Reference, req.Signature)
	if err != nil {
		writeCallbackError(w, err, "callback could not be accepted")
		return
	}
	writeJSON(w, http.StatusAccepted, event)
}

func (e *Env) handleCallbackEvent(w http.ResponseWriter, r *http.Request, workspaceSlug, eventID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	event, err := callbacks.NewService(e.DB).GetEvent(r.Context(), workspaceSlug, eventID)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			writeError(w, http.StatusNotFound, "callback event not found")
		case errors.Is(err, callbacks.ErrInvalidInput):
			writeError(w, http.StatusUnprocessableEntity, "invalid callback event request")
		default:
			writeError(w, http.StatusServiceUnavailable, "callback event unavailable")
		}
		return
	}
	writeJSON(w, http.StatusOK, event)
}

func writeCallbackError(w http.ResponseWriter, err error, validationMessage string) {
	switch {
	case errors.Is(err, callbacks.ErrInvalidSignature):
		writeError(w, http.StatusUnauthorized, "invalid callback signature")
	case errors.Is(err, callbacks.ErrInvalidInput):
		writeError(w, http.StatusUnprocessableEntity, validationMessage)
	default:
		writeError(w, http.StatusServiceUnavailable, "callback service unavailable")
	}
}
