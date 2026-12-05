package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/batch"
)

func (e *Env) handleBatchExportPreview(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	var req struct {
		Items []batch.Item `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	items, err := batch.NewService(e.DB).Preview(r.Context(), e.Config, workspaceSlug, req.Items)
	if err != nil {
		writeBatchExportError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (e *Env) handleReviewedBatchExport(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	var req struct {
		Items []batch.Item `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	items, err := batch.NewService(e.DB).ReviewedPreview(r.Context(), e.Config, workspaceSlug, req.Items)
	if err != nil {
		writeBatchExportError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func writeBatchExportError(w http.ResponseWriter, err error) {
	if errors.Is(err, batch.ErrNotFound) {
		writeError(w, http.StatusNotFound, "source export not found")
		return
	}
	writeError(w, http.StatusUnprocessableEntity, "batch export preview could not be completed")
}
