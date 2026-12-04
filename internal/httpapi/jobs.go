package httpapi

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
)

func newProcessingJob(workspaceID, membershipID, kind string, payload map[string]any) domain.ProcessingJob {
	now := time.Now().UTC().Format(time.RFC3339)
	return domain.ProcessingJob{
		ID: resourceID("job"), WorkspaceID: workspaceID, RequestedBy: membershipID, Kind: kind,
		Payload: payload, Status: "queued", AvailableAt: now, CreatedAt: now, UpdatedAt: now,
	}
}

func outboxForJob(job domain.ProcessingJob) domain.OutboxItem {
	return domain.OutboxItem{ID: "outbox-" + job.ID, JobID: job.ID, Status: "queued", AvailableAt: job.AvailableAt, CreatedAt: job.CreatedAt}
}

func (e *Env) createJob(workspaceID, membershipID, kind string, payload map[string]any) (domain.ProcessingJob, error) {
	job := newProcessingJob(workspaceID, membershipID, kind, payload)
	if kind == domain.JobKindExportRender {
		return job, store.CreateProcessingJob(e.DB, job)
	}
	return job, store.EnqueueProcessingJob(e.DB, job, outboxForJob(job))
}

func (e *Env) recordCompletedJob(workspaceID, membershipID, kind string, payload map[string]any, result map[string]any) domain.ProcessingJob {
	now := time.Now().UTC().Format(time.RFC3339)
	job := domain.ProcessingJob{
		ID: resourceID("job"), WorkspaceID: workspaceID, RequestedBy: membershipID, Kind: kind,
		Payload: payload, Status: "completed", Result: result, Attempts: 1,
		CreatedAt: now, StartedAt: now, FinishedAt: now, UpdatedAt: now,
	}
	_ = store.CreateProcessingJob(e.DB, job)
	return job
}

func (e *Env) dispatchJob(w http.ResponseWriter, r *http.Request, workspaceSlug string, jobID string) bool {
	ctx, cancel := e.GRPC.InternalContext(r.Context())
	defer cancel()
	_, err := e.GRPC.Jobs.Dispatch(ctx, &processingv1.DispatchJobRequest{WorkspaceSlug: workspaceSlug, JobId: jobID})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "processing service unavailable")
		return false
	}
	return true
}

func (e *Env) jobView(job domain.ProcessingJob, workspaceSlug string) map[string]any {
	artifacts, _ := store.ListArtifactsByJob(e.DB, job.ID)
	result := map[string]any{}
	for key, value := range job.Result {
		result[key] = value
	}
	if len(artifacts) > 0 {
		result["artifacts"] = artifacts
	}
	view := map[string]any{
		"id":             job.ID,
		"kind":           job.Kind,
		"status":         job.Status,
		"workspace_slug": workspaceSlug,
		"requested_by":   job.RequestedBy,
		"attempts":       job.Attempts,
		"created_at":     job.CreatedAt,
		"started_at":     job.StartedAt,
		"finished_at":    job.FinishedAt,
		"result_ready":   job.Status == "completed" && len(artifacts) > 0,
	}
	if job.Status == "completed" {
		view["result"] = result
	}
	if job.Status == "failed" {
		view["error"] = map[string]string{"code": "processing_failed", "message": "processing did not complete"}
	}
	if value, ok := job.Payload["format"]; ok {
		view["format"] = value
	}
	if value, ok := job.Payload["profile_name"]; ok {
		view["profile_name"] = value
	}
	return view
}

func (e *Env) handleProcessingJobStatus(w http.ResponseWriter, r *http.Request, workspaceSlug, jobID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	job, err := store.GetProcessingJobForWorkspace(e.DB, workspace.ID, jobID)
	if err != nil {
		writeError(w, http.StatusNotFound, "processing job not found")
		return
	}
	writeJSON(w, http.StatusOK, e.jobView(job, workspaceSlug))
}

func (e *Env) handleArtifactDownload(w http.ResponseWriter, r *http.Request, workspaceSlug, artifactID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	artifact, err := store.GetArtifactForWorkspace(e.DB, workspace.ID, artifactID)
	if err != nil {
		writeError(w, http.StatusNotFound, "artifact not found")
		return
	}
	e.writeArtifact(w, artifact.StorageKey, artifact.ContentType)
}

func (e *Env) writeArtifact(w http.ResponseWriter, storageKey, contentType string) {
	content, err := runtime.ReadFile(filepath.Join(e.Config.DataRoot, storageKey))
	if err != nil {
		writeError(w, http.StatusNotFound, "artifact content not found")
		return
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}
