package httpapi

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/httpx"
	"github.com/weizn11/atlas-local-docs/internal/network"
)

func (e *Env) handleNetworkSummary(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	clientIP, err := httpx.ClientIP(r.RemoteAddr, r.Header.Get("X-Forwarded-For"))
	if err != nil {
		writeError(w, http.StatusForbidden, "invalid client address")
		return
	}
	e.writeNetworkSummary(w, workspaceSlug, clientIP)
}

func (e *Env) handleReviewedNetworkSummary(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	clientIP, err := httpx.TrustedClientIP(r.RemoteAddr, r.Header.Get("X-Forwarded-For"), e.Config.TrustedProxies)
	if err != nil {
		if errors.Is(err, httpx.ErrUntrustedProxy) {
			writeError(w, http.StatusForbidden, "untrusted proxy")
		} else {
			writeError(w, http.StatusForbidden, "invalid client address")
		}
		return
	}
	e.writeNetworkSummary(w, workspaceSlug, clientIP)
}

func (e *Env) writeNetworkSummary(w http.ResponseWriter, workspaceSlug, clientIP string) {
	item, err := network.NewService(e.DB, clientIP).Summary(workspaceSlug)
	if err != nil {
		switch {
		case errors.Is(err, network.ErrNotInternal):
			writeError(w, http.StatusForbidden, "network summary is restricted to internal clients")
		case errors.Is(err, sql.ErrNoRows):
			writeError(w, http.StatusNotFound, "workspace not found")
		default:
			writeError(w, http.StatusServiceUnavailable, "network summary unavailable")
		}
		return
	}
	writeJSON(w, http.StatusOK, item)
}
