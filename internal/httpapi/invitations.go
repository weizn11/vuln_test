package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func (e *Env) handleCreateInvitation(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner")
	if !ok {
		return
	}
	var req struct {
		Email            string `json:"email"`
		Role             string `json:"role"`
		ExpiresInSeconds int    `json:"expires_in_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || (req.Role != "viewer" && req.Role != "editor") {
		writeError(w, http.StatusUnprocessableEntity, "valid email and role are required")
		return
	}
	if req.ExpiresInSeconds <= 0 || req.ExpiresInSeconds > 86400 {
		req.ExpiresInSeconds = 3600
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	now := time.Now().UTC()
	item := domain.Invitation{
		ID: resourceID("invite"), Token: tokenString(), Email: req.Email, WorkspaceID: workspace.ID,
		Role: req.Role, Status: "pending", InvitedBy: session.Membership.ID,
		CreatedAt: now.Format(time.RFC3339), ExpiresAt: now.Add(time.Duration(req.ExpiresInSeconds) * time.Second).Format(time.RFC3339),
	}
	if err := store.CreateInvitation(e.DB, item); err != nil {
		writeError(w, http.StatusConflict, "invitation could not be created")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"id": item.ID, "token": item.Token, "email": item.Email, "workspace_slug": workspaceSlug,
		"role": item.Role, "status": item.Status, "expires_at": item.ExpiresAt,
	})
}

func (e *Env) handleAcceptInvitation(w http.ResponseWriter, r *http.Request) {
	session := sessionFromContext(r.Context())
	var req struct {
		Token         string `json:"token"`
		WorkspaceSlug string `json:"workspace_slug"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	invite, err := store.GetInvitationByToken(e.DB, req.Token)
	if err != nil || invite.Status != "pending" || !strings.EqualFold(invite.Email, session.User.Email) {
		writeError(w, http.StatusNotFound, "invitation not found")
		return
	}
	expires, err := time.Parse(time.RFC3339, invite.ExpiresAt)
	if err != nil || !expires.After(time.Now().UTC()) {
		writeError(w, http.StatusConflict, "invitation is no longer active")
		return
	}
	workspaceSlug := req.WorkspaceSlug
	if workspaceSlug == "" {
		workspace, workspaceErr := store.WorkspaceByID(e.DB, invite.WorkspaceID)
		if workspaceErr != nil {
			writeError(w, http.StatusNotFound, "workspace not found")
			return
		}
		workspaceSlug = workspace.Slug
	}
	workspace, err := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace not found")
		return
	}
	if _, err := store.MembershipForWorkspace(e.DB, session.User.ID, workspaceSlug); err == nil {
		writeError(w, http.StatusConflict, "membership already exists")
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	membership := domain.Membership{
		ID: resourceID("m"), WorkspaceID: workspace.ID, UserID: session.User.ID, Role: invite.Role,
		Status: "active", Title: session.User.DisplayName, WorkspaceSlug: workspace.Slug, WorkspaceName: workspace.Name,
		Profile: map[string]any{"display_name": session.User.DisplayName}, Preferences: map[string]any{},
	}
	tx, err := e.DB.Begin()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "membership storage unavailable")
		return
	}
	defer tx.Rollback()
	if err := store.CreateMembershipTx(tx, membership); err != nil {
		writeError(w, http.StatusConflict, "membership could not be created")
		return
	}
	if err := store.UpdateInvitationStatusTx(tx, invite.ID, "accepted", session.User.ID, now); err != nil {
		writeError(w, http.StatusConflict, "invitation could not be completed")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusConflict, "invitation could not be completed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"membership": membership, "session": map[string]any{"user": session.User, "workspace": workspace}})
}
