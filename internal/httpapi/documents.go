package httpapi

import (
	"net/http"

	"github.com/wayne/vuln_test/internal/store"
)

func (e *Env) handleDocuments(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	var (
		items any
		err   error
	)
	if q := r.URL.Query().Get("q"); q != "" {
		items, err = store.SearchDocumentsRaw(e.DB, workspaceSlug, q)
	} else {
		items, err = store.ListDocuments(e.DB, workspaceSlug)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (e *Env) handleDocumentDetail(w http.ResponseWriter, r *http.Request, workspaceSlug, documentID string) {
	item, err := store.GetDocument(e.DB, workspaceSlug, documentID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}
