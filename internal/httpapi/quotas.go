package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/quotas"
)

func (e *Env) handleCreateQuotaReservation(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	amount, ok := decodeQuotaAmount(w, r)
	if !ok {
		return
	}
	item, err := quotas.NewService(e.DB).CreateReservation(workspaceSlug, amount, session.Membership.ID)
	if err != nil {
		writeQuotaError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleConfirmQuotaReservation(w http.ResponseWriter, r *http.Request, workspaceSlug, reservationID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	item, err := quotas.NewService(e.DB).ConfirmReservation(workspaceSlug, reservationID)
	if err != nil {
		writeQuotaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (e *Env) handleCreateQuotaAuthorization(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	amount, ok := decodeQuotaAmount(w, r)
	if !ok {
		return
	}
	item, err := quotas.NewService(e.DB).CreateAuthorization(workspaceSlug, amount, session.Membership.ID)
	if err != nil {
		writeQuotaError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleConfirmQuotaAuthorization(w http.ResponseWriter, r *http.Request, workspaceSlug, reservationID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	item, err := quotas.NewService(e.DB).ConfirmAuthorization(workspaceSlug, reservationID)
	if err != nil {
		writeQuotaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (e *Env) handleWorkspaceQuota(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	item, err := quotas.NewService(e.DB).Get(workspaceSlug)
	if err != nil {
		writeQuotaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func decodeQuotaAmount(w http.ResponseWriter, r *http.Request) (int, bool) {
	var req struct {
		Amount int `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return 0, false
	}
	if req.Amount <= 0 || req.Amount > quotas.MaxAmount {
		writeError(w, http.StatusUnprocessableEntity, quotas.ErrInvalidAmount.Error())
		return 0, false
	}
	return req.Amount, true
}

func writeQuotaError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, quotas.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, quotas.ErrInvalidAmount):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, quotas.ErrCapacity), errors.Is(err, quotas.ErrInvalidState):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "quota operation could not be completed")
	}
}
