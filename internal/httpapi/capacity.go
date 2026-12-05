package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/capacity"
)

func (e *Env) handleCreateCapacityLease(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	e.createCapacityLease(w, r, workspaceSlug, false)
}

func (e *Env) handleCreateCapacityReservation(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	e.createCapacityLease(w, r, workspaceSlug, true)
}

func (e *Env) createCapacityLease(w http.ResponseWriter, r *http.Request, workspaceSlug string, reviewed bool) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	resource, ok := decodeCapacityResource(w, r)
	if !ok {
		return
	}
	item, err := capacity.ForDB(e.DB, e.Config).Acquire(workspaceSlug, resource, reviewed)
	if err != nil {
		writeCapacityError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleCapacitySummary(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	writeJSON(w, http.StatusOK, capacity.ForDB(e.DB, e.Config).Summary())
}

func decodeCapacityResource(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req struct {
		Resource string `json:"resource"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid json")
		return "", false
	}
	if len(req.Resource) < 1 || len(req.Resource) > capacity.MaxResourceLength {
		writeError(w, http.StatusUnprocessableEntity, capacity.ErrInvalidResource.Error())
		return "", false
	}
	return req.Resource, true
}

func writeCapacityError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, capacity.ErrInvalidResource):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, capacity.ErrCapacity):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, capacity.ErrInspection):
		writeError(w, http.StatusServiceUnavailable, "capacity inspection failed")
	case errors.Is(err, capacity.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusServiceUnavailable, "capacity storage unavailable")
	}
}
