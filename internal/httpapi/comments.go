package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/comments"
)

func (e *Env) handleCreateComment(w http.ResponseWriter, r *http.Request, workspaceSlug, documentID string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Body     string `json:"body"`
		ParentID string `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	item, err := comments.NewService(e.DB).Create(workspaceSlug, documentID, session.Membership.ID, req.Body, req.ParentID)
	if err != nil {
		writeCommentError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleDocumentComments(w http.ResponseWriter, r *http.Request, workspaceSlug, documentID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	items, err := comments.NewService(e.DB).List(workspaceSlug, documentID)
	if err != nil {
		writeCommentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (e *Env) handleResolveComment(w http.ResponseWriter, r *http.Request, workspaceSlug, commentID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	item, err := comments.NewService(e.DB).Resolve(workspaceSlug, commentID)
	if err != nil {
		writeCommentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func writeCommentError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, comments.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, comments.ErrInvalidBody), errors.Is(err, comments.ErrInvalidParent):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, comments.ErrAlreadyResolved):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "comment operation could not be completed")
	}
}
