package httpapi

import (
	"fmt"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/eventbus"
	"github.com/weizn11/atlas-local-docs/internal/realtime"
)

func (e *Env) handleWorkspaceEvents(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	e.handleWorkspaceEventStream(w, r, workspaceSlug, false)
}

func (e *Env) handleWorkspaceEventReview(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	e.handleWorkspaceEventStream(w, r, workspaceSlug, true)
}

func (e *Env) handleWorkspaceEventStream(w http.ResponseWriter, r *http.Request, workspaceSlug string, reviewed bool) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug)
	if !ok {
		return
	}
	if _, ok := w.(http.Flusher); !ok {
		writeError(w, http.StatusInternalServerError, "streaming is unsupported")
		return
	}

	header := w.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-store")
	header.Set("X-Accel-Buffering", "no")
	header.Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	if _, err := fmt.Fprint(w, ": connected\n\n"); err != nil {
		return
	}
	w.(http.Flusher).Flush()

	service := realtime.NewService(e.DB, eventbus.Default())
	userID := session.User.ID
	workspaceID := session.Membership.WorkspaceID
	if reviewed {
		_ = service.ReviewedStream(r.Context(), w, userID, workspaceSlug, workspaceID)
		return
	}
	_ = service.Stream(r.Context(), w, userID, workspaceSlug, workspaceID)
}
