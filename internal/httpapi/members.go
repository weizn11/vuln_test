package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/wayne/vuln_test/internal/store"
)

func (e *Env) handleUpdateMember(w http.ResponseWriter, r *http.Request, workspaceSlug, membershipID string) {
	_ = workspaceSlug
	var raw map[string]any
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := store.UpdateMembershipRaw(e.DB, membershipID, raw); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	item, err := store.GetMembership(e.DB, membershipID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}
