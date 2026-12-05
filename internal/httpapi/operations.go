package httpapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/weizn11/atlas-local-docs/internal/auditlog"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func (e *Env) handleOperationAudit(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	workspace, err := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if err != nil {
		writeOperationAuditWorkspaceError(w, err)
		return
	}
	e.writeOperationAuditEvents(w, r, workspace.ID)
}

func (e *Env) handleOperationAccessReview(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner"); !ok {
		return
	}
	workspace, err := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if err != nil {
		writeOperationAuditWorkspaceError(w, err)
		return
	}
	e.writeOperationAuditEvents(w, r, workspace.ID)
}

func (e *Env) writeOperationAuditEvents(w http.ResponseWriter, r *http.Request, workspaceID string) {
	limit := 50
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 {
			writeError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		limit = parsed
	}
	items, err := auditlog.NewService(e.DB).List(r.Context(), workspaceID, limit)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "audit storage unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func writeOperationAuditWorkspaceError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "workspace not found")
		return
	}
	writeError(w, http.StatusServiceUnavailable, "workspace storage unavailable")
}
