package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/releases"
)

func (e *Env) handleCreateReleaseRequest(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	var req struct {
		DocumentID string `json:"document_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.DocumentID == "" {
		writeError(w, http.StatusUnprocessableEntity, "document_id is required")
		return
	}
	item, err := releases.NewService(e.DB).Create(workspaceSlug, req.DocumentID, session.Membership.ID)
	if err != nil {
		writeReleaseError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleSubmitReleaseRequest(w http.ResponseWriter, r *http.Request, workspaceSlug, requestID string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	item, err := releases.NewService(e.DB).Submit(workspaceSlug, requestID, session.Membership.ID)
	if err != nil {
		writeReleaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (e *Env) handleApproveReleaseRequest(w http.ResponseWriter, r *http.Request, workspaceSlug, requestID string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner")
	if !ok {
		return
	}
	item, err := releases.NewService(e.DB).Approve(workspaceSlug, requestID, session.Membership.ID)
	if err != nil {
		writeReleaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (e *Env) handlePublishDocument(w http.ResponseWriter, r *http.Request, workspaceSlug, documentID string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	approvalID, ok := decodeApprovalID(w, r)
	if !ok {
		return
	}
	item, err := releases.NewService(e.DB).Publish(workspaceSlug, documentID, approvalID, session.Membership.ID)
	if err != nil {
		writeReleaseError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handlePublishDocumentVersion(w http.ResponseWriter, r *http.Request, workspaceSlug, documentID string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	approvalID, ok := decodeApprovalID(w, r)
	if !ok {
		return
	}
	item, err := releases.NewService(e.DB).PublishVersion(workspaceSlug, documentID, approvalID, session.Membership.ID)
	if err != nil {
		writeReleaseError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleGetReleaseRequest(w http.ResponseWriter, r *http.Request, workspaceSlug, requestID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	item, err := releases.NewService(e.DB).Get(workspaceSlug, requestID)
	if err != nil {
		writeReleaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func decodeApprovalID(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req struct {
		ApprovalID string `json:"approval_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return "", false
	}
	if req.ApprovalID == "" {
		writeError(w, http.StatusUnprocessableEntity, "approval_id is required")
		return "", false
	}
	return req.ApprovalID, true
}

func writeReleaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, releases.ErrNotFound):
		writeError(w, http.StatusNotFound, "release resource not found")
	case errors.Is(err, releases.ErrNotRequester):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, releases.ErrSelfApproval):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, releases.ErrDocumentMismatch), errors.Is(err, releases.ErrVersionMismatch):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, releases.ErrInvalidState), errors.Is(err, releases.ErrConflict):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "release operation could not be completed")
	}
}
