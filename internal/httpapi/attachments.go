package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"mime"
	"net/http"
	"path/filepath"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func (e *Env) handleUploadAttachment(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "invalid or oversized multipart payload")
		return
	}
	workspace, err := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace not found")
		return
	}
	documentID := r.FormValue("document_id")
	if documentID != "" {
		if _, err := store.GetDocumentForWorkspace(e.DB, workspace.ID, documentID); err != nil {
			writeError(w, http.StatusNotFound, "document not found")
			return
		}
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file")
		return
	}
	defer file.Close()

	storageKey := filepath.Join("storage", workspaceSlug, "attachments", header.Filename)
	target := filepath.Join(e.Config.DataRoot, storageKey)
	saved, size, err := runtime.SaveUploadedFile(e.Config, filepath.Dir(target), filepath.Base(target), file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "attachment storage unavailable")
		return
	}
	data, err := runtime.ReadFile(saved)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "attachment verification unavailable")
		return
	}
	sum := sha256.Sum256(data)
	item := domain.Attachment{
		ID: resourceID("att"), WorkspaceID: workspace.ID, DocumentID: documentID,
		OriginalName: header.Filename, ContentType: header.Header.Get("Content-Type"),
		StorageKey: storageKey, SizeBytes: size, Checksum: hex.EncodeToString(sum[:]), SourceKind: "upload",
	}
	if item.ContentType == "" {
		item.ContentType = "application/octet-stream"
	}
	if err := store.CreateAttachment(e.DB, item); err != nil {
		writeError(w, http.StatusConflict, "attachment could not be registered")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleDownloadAttachment(w http.ResponseWriter, r *http.Request, workspaceSlug, attachmentID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	item, err := store.GetAttachmentByID(e.DB, attachmentID)
	if err != nil {
		writeError(w, http.StatusNotFound, "attachment not found")
		return
	}
	content, err := runtime.ReadFile(filepath.Join(e.Config.DataRoot, item.StorageKey))
	if err != nil {
		writeError(w, http.StatusNotFound, "attachment content not found")
		return
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": item.OriginalName})
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", item.ContentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}
