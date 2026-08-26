package httpapi

import (
	"context"
	"net/http"

	authsvc "github.com/wayne/vuln_test/internal/auth"
	"github.com/wayne/vuln_test/internal/store"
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
			writeUnauthorized(w)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), sessionContextKey{}, session)))
	}
}

func sessionFromContext(ctx context.Context) store.SessionContext {
	v, _ := ctx.Value(sessionContextKey{}).(store.SessionContext)
	return v
}
