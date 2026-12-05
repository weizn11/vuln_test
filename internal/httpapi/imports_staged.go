package httpapi

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	appimports "github.com/weizn11/atlas-local-docs/internal/imports"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func (e *Env) handleStageImport(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if !stagedImportMethod(w, r) {
		return
	}
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, appimports.MaxArchiveBytes)
	if err := r.ParseMultipartForm(appimports.MaxArchiveBytes); err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "invalid or oversized multipart payload")
		return
	}
	file, header, err := r.FormFile("archive")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing archive")
		return
	}
	defer file.Close()
	body, err := io.ReadAll(io.LimitReader(file, appimports.MaxArchiveBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "archive could not be read")
		return
	}
	batch, err := appimports.Stage(e.DB, e.Config, workspaceSlug, session.Membership.ID, header.Filename, body, r.FormValue("import_kind"))
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "import package could not be staged")
		return
	}
	writeJSON(w, http.StatusCreated, importView(batch, domain.ProcessingJob{}))
}

func (e *Env) handleLinkStagedResource(w http.ResponseWriter, r *http.Request, workspaceSlug, batchID string) {
	if !stagedImportMethod(w, r) {
		return
	}
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	if _, ok := e.importBatchForWorkspace(w, workspaceSlug, batchID); !ok {
		return
	}
	var req struct {
		Entry  string `json:"entry"`
		Target string `json:"target"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := appimports.LinkStagedResource(e.DB, e.Config, batchID, req.Entry, req.Target); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "staged resource could not be linked")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"batch_id": batchID, "entry": req.Entry, "status": "staged"})
}

func (e *Env) handleFinalizeStagedImport(w http.ResponseWriter, r *http.Request, workspaceSlug, batchID string) {
	if !stagedImportMethod(w, r) {
		return
	}
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	if _, ok := e.importBatchForWorkspace(w, workspaceSlug, batchID); !ok {
		return
	}
	ids, err := appimports.FinalizeStaged(e.DB, e.Config, batchID)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "staged import could not be finalized")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"batch_id": batchID, "status": "completed", "attachment_ids": ids})
}

func (e *Env) handleFinalizeStagedImportVersion(w http.ResponseWriter, r *http.Request, workspaceSlug, batchID string) {
	if !stagedImportMethod(w, r) {
		return
	}
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	if _, ok := e.importBatchForWorkspace(w, workspaceSlug, batchID); !ok {
		return
	}
	ids, err := appimports.FinalizeStagedVersion(e.DB, e.Config, batchID)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "staged import could not be finalized")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"batch_id": batchID, "status": "completed", "attachment_ids": ids})
}

func stagedImportMethod(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodPost {
		return true
	}
	w.Header().Set("Allow", http.MethodPost)
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	return false
}

func (e *Env) importBatchForWorkspace(w http.ResponseWriter, workspaceSlug, batchID string) (domain.ImportBatch, bool) {
	workspace, err := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace not found")
		return domain.ImportBatch{}, false
	}
	batch, err := store.GetImportBatch(e.DB, batchID)
	if err != nil || batch.WorkspaceID != workspace.ID {
		writeError(w, http.StatusNotFound, "import not found")
		return domain.ImportBatch{}, false
	}
	return batch, true
}
