package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"

	authsvc "github.com/weizn11/atlas-local-docs/internal/auth"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

type sessionContextKey struct{}

func (e *Env) requireSession(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID, err := authsvc.SessionID(r)
		if err != nil {
			writeUnauthorized(w)
			return
		}
		session, err := e.Auth.Session(sessionID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeUnauthorized(w)
			} else {
				log.Printf("session lookup failed: %v", err)
				writeError(w, http.StatusServiceUnavailable, "session storage unavailable")
			}
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), sessionContextKey{}, session)))
	}
}

func sessionFromContext(ctx context.Context) store.SessionContext {
	v, _ := ctx.Value(sessionContextKey{}).(store.SessionContext)
	return v
}
