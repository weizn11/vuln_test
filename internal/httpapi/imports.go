package httpapi

import (
	"io"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	appimports "github.com/weizn11/atlas-local-docs/internal/imports"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func (e *Env) handleCreateImport(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "invalid or oversized multipart payload")
		return
	}
	file, header, err := r.FormFile("archive")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing archive")
		return
	}
	defer file.Close()
	body, err := io.ReadAll(io.LimitReader(file, 32<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "archive could not be read")
		return
	}
	batch, err := appimports.Submit(e.DB, e.Config, workspaceSlug, session.Membership.ID, r.FormValue("import_kind"), header.Filename, body)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "import package could not be processed")
		return
	}
	job := e.recordCompletedJob(batch.WorkspaceID, session.Membership.ID, domain.JobKindImportProcess,
		map[string]any{"batch_id": batch.ID, "import_kind": batch.ImportKind}, map[string]any{"summary": "import applied"})
	writeJSON(w, http.StatusAccepted, importView(batch, job))
}

func importView(batch domain.ImportBatch, job domain.ProcessingJob) map[string]any {
	view := map[string]any{
		"id": batch.ID, "workspace_id": batch.WorkspaceID, "archive_name": batch.ArchiveName,
		"import_kind": batch.ImportKind, "status": batch.Status, "created_at": batch.CreatedAt, "finished_at": batch.FinishedAt,
	}
	if batch.Manifest != nil {
		if resourceIDs, ok := batch.Manifest["resource_ids"]; ok {
			view["resource_ids"] = resourceIDs
		}
	}
	if job.ID != "" {
		view["job"] = map[string]any{"id": job.ID, "kind": job.Kind, "status": "completed", "result_ready": false}
	}
	return view
}

func (e *Env) handleImportStatus(w http.ResponseWriter, r *http.Request, workspaceSlug, batchID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	item, err := store.GetImportBatch(e.DB, batchID)
	if err != nil || item.WorkspaceID != workspace.ID {
		writeError(w, http.StatusNotFound, "import not found")
		return
	}
	writeJSON(w, http.StatusOK, importView(item, domain.ProcessingJob{}))
}
