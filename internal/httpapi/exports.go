package httpapi

import (
	"encoding/json"
	"net/http"
	"path/filepath"

	"github.com/wayne/vuln_test/internal/jobs"
	"github.com/wayne/vuln_test/internal/runtime"
	"github.com/wayne/vuln_test/internal/store"
	processingv1 "github.com/wayne/vuln_test/proto/processing/v1"
)

func (e *Env) handleCreateExport(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	session := sessionFromContext(r.Context())
	var req struct {
		DocumentID  string         `json:"document_id"`
		Format      string         `json:"format"`
		ProfileName string         `json:"profile_name"`
		Parameters  map[string]any `json:"parameters"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	workspace, err := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	job := jobs.NewExportJob(workspace.ID, req.DocumentID, session.Membership.ID, req.Format, req.ProfileName, req.Parameters)
	if err := store.CreateExportJob(e.DB, job); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	params := map[string]string{}
	for k, v := range req.Parameters {
		params[k] = toString(v)
	}
	ctx, cancel := e.GRPC.InternalContext(r.Context())
	defer cancel()
	resp, err := e.GRPC.Export.RunExport(ctx, &processingv1.RunExportRequest{
		WorkspaceSlug: workspaceSlug,
		JobId:         job.ID,
		DocumentId:    req.DocumentID,
		Format:        req.Format,
		ProfileName:   req.ProfileName,
		Parameters:    params,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{
		"id":           job.ID,
		"format":       req.Format,
		"profile_name": req.ProfileName,
		"status":       resp.Status,
		"result_ready": resp.Status == "completed",
	})
}

func (e *Env) handleExportStatus(w http.ResponseWriter, r *http.Request, workspaceSlug, jobID string) {
	job, err := store.GetExportJob(e.DB, jobID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":           job.ID,
		"format":       job.Format,
		"profile_name": job.ProfileName,
		"status":       job.Status,
		"result_ready": job.ResultKey != "",
		"workspace":    workspaceSlug,
	})
}

func (e *Env) handleDownloadExport(w http.ResponseWriter, r *http.Request, workspaceSlug, jobID string) {
	_ = workspaceSlug
	artifact, err := store.GetExportArtifactByJob(e.DB, jobID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	target := filepath.Join(e.Config.DataRoot, artifact.StorageKey)
	content, err := runtime.ReadFile(target)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	w.Header().Set("Content-Type", artifact.ContentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}

func toString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	data, _ := json.Marshal(v)
	return string(data)
}
