package httpapi

import (
	"crypto/sha1"
	"encoding/hex"
	"net/http"
	"path/filepath"
	"time"

	"github.com/wayne/vuln_test/internal/domain"
	"github.com/wayne/vuln_test/internal/runtime"
	"github.com/wayne/vuln_test/internal/store"
)

func (e *Env) handleUploadAttachment(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart payload")
		return
	}
	workspace, err := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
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
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	data, err := runtime.ReadFile(saved)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	sum := sha1.Sum(data)
	item := domain.Attachment{
		ID:           "att-" + time.Now().UTC().Format("20060102150405.000000000"),
		WorkspaceID:  workspace.ID,
		DocumentID:   r.FormValue("document_id"),
		OriginalName: header.Filename,
		ContentType:  header.Header.Get("Content-Type"),
		StorageKey:   storageKey,
		SizeBytes:    size,
		Checksum:     hex.EncodeToString(sum[:]),
		SourceKind:   "upload",
	}
	if item.ContentType == "" {
		item.ContentType = "application/octet-stream"
	}
	if err := store.CreateAttachment(e.DB, item); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleDownloadAttachment(w http.ResponseWriter, r *http.Request, workspaceSlug, attachmentID string) {
	_ = workspaceSlug
	item, err := store.GetAttachmentByID(e.DB, attachmentID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	content, err := runtime.ReadFile(filepath.Join(e.Config.DataRoot, item.StorageKey))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	w.Header().Set("Content-Type", item.ContentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}
