package httpapi

import (
	"database/sql"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/store"
)

func (e *Env) authorizeWorkspace(w http.ResponseWriter, r *http.Request, workspaceSlug string, roles ...string) (store.SessionContext, bool) {
	session := sessionFromContext(r.Context())
	membership, err := store.MembershipForWorkspace(e.DB, session.User.ID, workspaceSlug)
	if err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "workspace not found")
		} else {
			writeError(w, http.StatusServiceUnavailable, "membership storage unavailable")
		}
		return session, false
	}
	if len(roles) > 0 {
		allowed := false
		for _, role := range roles {
			if membership.Role == role {
				allowed = true
				break
			}
		}
		if !allowed {
			writeError(w, http.StatusForbidden, "insufficient workspace role")
			return session, false
		}
	}
	session.Membership = membership
	return session, true
}
