package httpapi

import (
	"net/http"

	"github.com/wayne/vuln_test/internal/store"
)

func (e *Env) handleWorkspaces(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	session := sessionFromContext(r.Context())
	items, err := store.ListWorkspacesForUser(e.DB, session.User.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
