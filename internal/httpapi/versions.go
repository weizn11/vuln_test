package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/weizn11/atlas-local-docs/internal/versions"
)

func (e *Env) handleCaptureDocumentVersion(w http.ResponseWriter, r *http.Request, workspaceSlug, documentID string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	item, err := versions.NewService(e.DB).CaptureVersion(workspaceSlug, documentID, session.Membership.ID)
	if err != nil {
		writeVersionError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleDocumentVersions(w http.ResponseWriter, r *http.Request, workspaceSlug, documentID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	items, err := versions.NewService(e.DB).ListVersions(workspaceSlug, documentID)
	if err != nil {
		writeVersionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (e *Env) handleDocumentVersion(w http.ResponseWriter, r *http.Request, workspaceSlug, documentID, versionText string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	version, err := strconv.Atoi(versionText)
	if err != nil || version <= 0 {
		writeError(w, http.StatusUnprocessableEntity, versions.ErrInvalidVersion.Error())
		return
	}
	item, err := versions.NewService(e.DB).GetVersion(workspaceSlug, documentID, version)
	if err != nil {
		writeVersionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func writeVersionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, versions.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, versions.ErrConflict):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, versions.ErrInvalidVersion):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "document version operation could not be completed")
	}
}
