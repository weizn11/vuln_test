package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/folders"
)

func (e *Env) handleCreateFolder(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Name     string `json:"name"`
		Slug     string `json:"slug"`
		ParentID string `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	item, err := folders.NewService(e.DB).Create(workspaceSlug, session.Membership.ID, req.Name, req.Slug, req.ParentID)
	if err != nil {
		writeFolderError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleFolders(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	items, err := folders.NewService(e.DB).List(workspaceSlug)
	if err != nil {
		writeFolderError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func writeFolderError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, folders.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, folders.ErrConflict):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, folders.ErrInvalidName), errors.Is(err, folders.ErrInvalidSlug), errors.Is(err, folders.ErrInvalidParent):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "folder operation could not be completed")
	}
}
