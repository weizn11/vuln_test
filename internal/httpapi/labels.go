package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/automation"
	"github.com/weizn11/atlas-local-docs/internal/eventbus"
)

func (e *Env) handleUpdateDocumentLabel(w http.ResponseWriter, r *http.Request, workspaceSlug, documentID string) {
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
		Value    string `json:"value"`
		Category string `json:"category"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	result, err := automation.NewService(e.DB, e.GRPC, eventbus.Default()).UpdateLabel(
		r.Context(), workspaceSlug, documentID, session.Membership.ID, req.Name, req.Value, req.Category,
	)
	if err != nil {
		switch {
		case errors.Is(err, automation.ErrInvalidLabel):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, sql.ErrNoRows):
			writeError(w, http.StatusNotFound, "document not found")
		case errors.Is(err, automation.ErrDispatch):
			writeError(w, http.StatusServiceUnavailable, "processing service unavailable")
		default:
			writeError(w, http.StatusInternalServerError, "document label could not be updated")
		}
		return
	}
	writeJSON(w, http.StatusAccepted, result)
}
