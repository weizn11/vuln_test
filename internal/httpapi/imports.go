package httpapi

import (
	"io"
	"net/http"

	appimports "github.com/wayne/vuln_test/internal/imports"
	"github.com/wayne/vuln_test/internal/store"
)

func (e *Env) handleCreateImport(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart payload")
		return
	}
	file, header, err := r.FormFile("archive")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing archive")
		return
	}
	defer file.Close()
	body, err := io.ReadAll(file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	session := sessionFromContext(r.Context())
	batch, err := appimports.Submit(e.DB, e.Config, workspaceSlug, session.Membership.ID, r.FormValue("import_kind"), header.Filename, body)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, batch)
}

func (e *Env) handleImportStatus(w http.ResponseWriter, r *http.Request, workspaceSlug, batchID string) {
	_ = workspaceSlug
	item, err := store.GetImportBatch(e.DB, batchID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}
