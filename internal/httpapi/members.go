package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/eventbus"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func (e *Env) handleListMembers(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	items, err := store.ListMembershipsForWorkspace(e.DB, workspace.ID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "membership storage unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (e *Env) handleGetMember(w http.ResponseWriter, r *http.Request, workspaceSlug, membershipID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	item, err := store.GetMembership(e.DB, membershipID)
	if err != nil || item.WorkspaceID != workspace.ID {
		writeError(w, http.StatusNotFound, "membership not found")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (e *Env) handleUpdateMember(w http.ResponseWriter, r *http.Request, workspaceSlug, membershipID string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug)
	if !ok {
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	target, err := store.GetMembership(e.DB, membershipID)
	if err != nil || target.WorkspaceID != workspace.ID {
		writeError(w, http.StatusNotFound, "membership not found")
		return
	}
	if target.UserID != session.User.ID && session.Membership.Role != "owner" {
		writeError(w, http.StatusForbidden, "membership is not editable")
		return
	}
	var raw map[string]any
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := store.UpdateMembershipFields(e.DB, membershipID, raw); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "membership could not be updated")
		return
	}
	item, err := store.GetMembership(e.DB, membershipID)
	if err != nil {
		writeError(w, http.StatusNotFound, "membership not found")
		return
	}
	eventbus.Default().PublishContext(r.Context(), eventbus.Event{
		Topic: "membership.changed", WorkspaceID: workspace.ID, ActorID: item.UserID,
		Data: map[string]any{"membership_id": item.ID, "user_id": item.UserID, "role": item.Role, "status": item.Status},
	})
	writeJSON(w, http.StatusOK, item)
}
