package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
)

func (e *Env) handleCreateExport(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	var req struct {
		DocumentID  string         `json:"document_id"`
		Format      string         `json:"format"`
		ProfileName string         `json:"profile_name"`
		OutputName  string         `json:"output_name"`
		Parameters  map[string]any `json:"parameters"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.OutputName == "" && req.Parameters != nil {
		req.OutputName, _ = req.Parameters["output_name"].(string)
	}
	if req.DocumentID == "" || req.OutputName == "" {
		writeError(w, http.StatusUnprocessableEntity, "document_id and output_name are required")
		return
	}
	if req.Format == "" {
		req.Format = "txt"
	}
	if req.ProfileName == "" {
		req.ProfileName = "portable"
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if _, err := store.GetDocumentForWorkspace(e.DB, workspace.ID, req.DocumentID); err != nil {
		writeError(w, http.StatusNotFound, "document not found")
		return
	}
	kind := domain.JobKindExportRender
	if req.ProfileName == "archive-cover" {
		kind = domain.JobKindExportArchive
	}
	payload := map[string]any{"document_id": req.DocumentID, "format": req.Format, "profile_name": req.ProfileName, "output_name": req.OutputName}
	job, err := e.createJob(workspace.ID, session.Membership.ID, kind, payload)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "export could not be scheduled")
		return
	}
	if err := e.createExportRecord(job, session.Membership.ID, req.DocumentID, req.Format, req.ProfileName, req.OutputName, payload); err != nil {
		writeError(w, http.StatusInternalServerError, "export could not be registered")
		return
	}
	if kind == domain.JobKindExportArchive {
		if !e.dispatchJob(w, r, workspaceSlug, job.ID) {
			return
		}
		writeJSON(w, http.StatusAccepted, e.jobView(job, workspaceSlug))
		return
	}

	ctx, cancel := e.GRPC.InternalContext(r.Context())
	defer cancel()
	resp, err := e.GRPC.Export.RunExport(ctx, &processingv1.RunExportRequest{
		WorkspaceSlug: workspaceSlug, JobId: job.ID, DocumentId: req.DocumentID, Format: req.Format,
		ProfileName: req.ProfileName, Parameters: map[string]string{"output_name": req.OutputName},
	})
	if err != nil {
		_ = store.UpdateProcessingJobResult(e.DB, job.ID, "failed", "", nil, time.Now().UTC().Format(time.RFC3339), "renderer unavailable")
		writeError(w, http.StatusUnprocessableEntity, "export renderer could not complete the request")
		return
	}
	e.completeSynchronousJob(job, resp.ResultKey)
	job, _ = store.GetProcessingJob(e.DB, job.ID)
	writeJSON(w, http.StatusAccepted, e.jobView(job, workspaceSlug))
}

func (e *Env) createExportRecord(job domain.ProcessingJob, membershipID, documentID, format, profileName, outputName string, payload map[string]any) error {
	return store.CreateExportJob(e.DB, domain.ExportJob{
		ID: job.ID, WorkspaceID: job.WorkspaceID, DocumentID: documentID, RequestedBy: membershipID,
		Format: format, ProfileName: profileName, OutputName: outputName, Parameters: payload,
		Status: job.Status, CreatedAt: job.CreatedAt, UpdatedAt: job.UpdatedAt,
		SourceJobID: stringPayload(payload, "source_job_id"), ShareGrantID: stringPayload(payload, "share_grant_id"),
	})
}

func stringPayload(payload map[string]any, key string) string {
	value, _ := payload[key].(string)
	return value
}

func (e *Env) completeSynchronousJob(job domain.ProcessingJob, resultKey string) {
	artifacts, _ := store.ListArtifactsByJob(e.DB, job.ID)
	if len(artifacts) == 0 {
		if legacy, err := store.GetExportArtifactByJob(e.DB, job.ID); err == nil {
			_ = store.CreateArtifact(e.DB, domain.Artifact{
				ID: resourceID("art"), JobID: job.ID, WorkspaceID: job.WorkspaceID, Name: stringPayload(job.Payload, "output_name"),
				Kind: job.Kind, StorageKey: legacy.StorageKey, ContentType: legacy.ContentType,
			})
		}
	}
	_ = store.UpdateProcessingJobResult(e.DB, job.ID, "completed", resultKey, map[string]any{"summary": "export generated"}, time.Now().UTC().Format(time.RFC3339), "")
	_ = store.UpdateExportJobResult(e.DB, job.ID, "completed", resultKey, time.Now().UTC().Format(time.RFC3339), "")
}

func (e *Env) handleExportStatus(w http.ResponseWriter, r *http.Request, workspaceSlug, jobID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	job, err := store.GetProcessingJobForWorkspace(e.DB, workspace.ID, jobID)
	if err != nil {
		writeError(w, http.StatusNotFound, "export not found")
		return
	}
	writeJSON(w, http.StatusOK, e.jobView(job, workspaceSlug))
}

func (e *Env) handleDownloadExport(w http.ResponseWriter, r *http.Request, workspaceSlug, jobID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if _, err := store.GetExportJobForWorkspace(e.DB, workspace.ID, jobID); err != nil {
		writeError(w, http.StatusNotFound, "export not found")
		return
	}
	artifacts, _ := store.ListArtifactsByJob(e.DB, jobID)
	if len(artifacts) > 0 {
		e.writeArtifact(w, artifacts[0].StorageKey, artifacts[0].ContentType)
		return
	}
	artifact, err := store.GetExportArtifactByJob(e.DB, jobID)
	if err != nil {
		writeError(w, http.StatusNotFound, "export artifact not found")
		return
	}
	e.writeArtifact(w, artifact.StorageKey, artifact.ContentType)
}

func (e *Env) handleCreateShare(w http.ResponseWriter, r *http.Request, workspaceSlug, jobID string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	var req struct {
		AllowClone       bool `json:"allow_clone"`
		ExpiresInSeconds int  `json:"expires_in_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	job, err := store.GetExportJobForWorkspace(e.DB, workspace.ID, jobID)
	if err != nil || job.Status != "completed" {
		writeError(w, http.StatusConflict, "only completed exports can be shared")
		return
	}
	if req.ExpiresInSeconds <= 0 || req.ExpiresInSeconds > 86400 {
		req.ExpiresInSeconds = 3600
	}
	now := time.Now().UTC()
	grant := domain.ShareGrant{
		ID: resourceID("share"), Token: tokenString(), SourceJobID: jobID, WorkspaceID: workspace.ID,
		Status: "active", AllowClone: req.AllowClone, CreatedBy: session.Membership.ID,
		CreatedAt: now.Format(time.RFC3339), ExpiresAt: now.Add(time.Duration(req.ExpiresInSeconds) * time.Second).Format(time.RFC3339),
	}
	if err := store.CreateShareGrant(e.DB, grant); err != nil {
		writeError(w, http.StatusConflict, "share could not be created")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"id": grant.ID, "share_token": grant.Token, "source_job_id": grant.SourceJobID,
		"allow_clone": grant.AllowClone, "expires_at": grant.ExpiresAt, "status": grant.Status,
	})
}

func (e *Env) handleCloneExport(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	var req struct {
		ShareToken  string `json:"share_token"`
		SourceJobID string `json:"source_job_id"`
		Format      string `json:"format"`
		ProfileName string `json:"profile_name"`
		OutputName  string `json:"output_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	grant, err := store.GetShareGrantByToken(e.DB, req.ShareToken)
	if err != nil || grant.Status != "active" || !grant.AllowClone || req.SourceJobID == "" {
		writeError(w, http.StatusNotFound, "share grant not found")
		return
	}
	expires, err := time.Parse(time.RFC3339, grant.ExpiresAt)
	if err != nil || !expires.After(time.Now().UTC()) {
		writeError(w, http.StatusConflict, "share grant is no longer active")
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if req.Format == "" {
		req.Format = "txt"
	}
	if req.ProfileName == "" {
		req.ProfileName = "portable"
	}
	if req.OutputName == "" {
		req.OutputName = "cloned-export.txt"
	}
	payload := map[string]any{"share_grant_id": grant.ID, "source_job_id": req.SourceJobID, "format": req.Format, "profile_name": req.ProfileName, "output_name": req.OutputName}
	job, err := e.createJob(workspace.ID, session.Membership.ID, domain.JobKindExportClone, payload)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "clone could not be scheduled")
		return
	}
	if err := e.createExportRecord(job, session.Membership.ID, "", req.Format, req.ProfileName, req.OutputName, payload); err != nil {
		writeError(w, http.StatusInternalServerError, "clone could not be registered")
		return
	}
	if !e.dispatchJob(w, r, workspaceSlug, job.ID) {
		return
	}
	writeJSON(w, http.StatusAccepted, e.jobView(job, workspaceSlug))
}

func toString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	data, _ := json.Marshal(v)
	return string(data)
}
