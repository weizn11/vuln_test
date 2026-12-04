package httpapi

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	authsvc "github.com/weizn11/atlas-local-docs/internal/auth"
)

func (e *Env) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	session, err := e.Auth.Login(req.Email, req.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			writeUnauthorized(w)
			return
		}
		log.Printf("login storage failed: %v", err)
		writeError(w, http.StatusServiceUnavailable, "session storage unavailable")
		return
	}
	authsvc.SetSessionCookie(w, session.SessionID)
	writeJSON(w, http.StatusOK, map[string]any{
		"user": map[string]any{
			"id":           session.User.ID,
			"email":        session.User.Email,
			"display_name": session.User.DisplayName,
		},
		"workspace": map[string]any{
			"id":            session.Workspace.ID,
			"slug":          session.Workspace.Slug,
			"name":          session.Workspace.Name,
			"role":          session.Membership.Role,
			"membership_id": session.Membership.ID,
		},
		"role":          session.Membership.Role,
		"membership_id": session.Membership.ID,
	})
}

func (e *Env) handleLogout(w http.ResponseWriter, r *http.Request) {
	sessionID, err := authsvc.SessionID(r)
	if err == nil {
		_ = e.Auth.Logout(sessionID)
	}
	authsvc.ClearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (e *Env) handleSession(w http.ResponseWriter, r *http.Request) {
	session := sessionFromContext(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"user": map[string]any{
			"id":           session.User.ID,
			"email":        session.User.Email,
			"display_name": session.User.DisplayName,
		},
		"workspace": map[string]any{
			"id":            session.Workspace.ID,
			"slug":          session.Workspace.Slug,
			"name":          session.Workspace.Name,
			"role":          session.Membership.Role,
			"membership_id": session.Membership.ID,
		},
		"role":          session.Membership.Role,
		"membership_id": session.Membership.ID,
	})
}
