package httpapi

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
)

func (e *Env) handleProbeIntegration(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	var req struct {
		TargetURL string `json:"target_url"`
		ProbeMode string `json:"probe_mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	ctx, cancel := e.GRPC.InternalContext(r.Context())
	defer cancel()
	resp, err := e.GRPC.Probe.RunProbe(ctx, &processingv1.RunProbeRequest{WorkspaceSlug: workspaceSlug, TargetUrl: req.TargetURL, ProbeMode: req.ProbeMode})
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "integration probe could not be completed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": resp.GetProbeId(), "status": resp.GetStatus(), "result_summary": resp.GetResultSummary(), "evidence_key": resp.GetEvidenceKey()})
}

func (e *Env) handleCreateIntegration(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	var req struct {
		Kind        string         `json:"kind"`
		DisplayName string         `json:"display_name"`
		TargetURL   string         `json:"target_url"`
		ProbeMode   string         `json:"probe_mode"`
		Schedule    map[string]any `json:"schedule"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Kind == "" {
		req.Kind = "fetcher"
	}
	allowOrigin := ""
	if req.Kind == "callback" {
		allowOrigin = e.Config.PartnerOrigin
		if allowOrigin == "" {
			writeError(w, http.StatusServiceUnavailable, "managed integration policy is unavailable")
			return
		}
	}
	target, err := url.Parse(req.TargetURL)
	if err != nil || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
		writeError(w, http.StatusUnprocessableEntity, "a valid HTTP target is required")
		return
	}
	if allowOrigin != "" && target.Scheme+"://"+target.Host != allowOrigin {
		writeError(w, http.StatusUnprocessableEntity, "target is outside the allowed origin")
		return
	}
	if req.DisplayName == "" {
		req.DisplayName = "Partner callback"
	}
	if req.ProbeMode == "" {
		req.ProbeMode = "summary"
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	item := domain.IntegrationEndpoint{
		ID: resourceID("int"), WorkspaceID: workspace.ID, Kind: req.Kind, DisplayName: req.DisplayName,
		TargetURL: req.TargetURL, AllowOrigin: allowOrigin, ProbeMode: req.ProbeMode, Schedule: req.Schedule, Status: "active",
	}
	immediate, _ := req.Schedule["run_immediately"].(bool)
	job := domain.ProcessingJob{}
	if immediate {
		job, err = e.createScheduledIntegration(item, session.Membership.ID)
	} else {
		err = store.CreateIntegration(e.DB, item)
	}
	if err != nil {
		writeError(w, http.StatusConflict, "integration could not be saved")
		return
	}
	response := map[string]any{"id": item.ID, "status": item.Status, "target_url": item.TargetURL, "allow_origin": item.AllowOrigin, "schedule": item.Schedule, "job": nil}
	if !immediate {
		writeJSON(w, http.StatusCreated, response)
		return
	}
	if !e.dispatchJob(w, r, workspaceSlug, job.ID) {
		return
	}
	response["status"] = "scheduled"
	response["job"] = e.jobView(job, workspaceSlug)
	writeJSON(w, http.StatusAccepted, response)
}

func (e *Env) createScheduledIntegration(item domain.IntegrationEndpoint, membershipID string) (domain.ProcessingJob, error) {
	job := newProcessingJob(item.WorkspaceID, membershipID, domain.JobKindIntegrationProbe, map[string]any{
		"integration_id": item.ID, "probe_mode": item.ProbeMode, "scheduled": true,
	})
	tx, err := e.DB.Begin()
	if err != nil {
		return job, err
	}
	defer tx.Rollback()
	if err := store.CreateIntegrationTx(tx, item); err != nil {
		return job, err
	}
	if err := store.CreateProcessingJobTx(tx, job); err != nil {
		return job, err
	}
	if err := store.CreateOutboxItemTx(tx, outboxForJob(job)); err != nil {
		return job, err
	}
	return job, tx.Commit()
}

func (e *Env) handleIntegrationDetail(w http.ResponseWriter, r *http.Request, workspaceSlug, integrationID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	item, err := store.GetIntegrationInWorkspace(e.DB, workspace.ID, integrationID)
	if err != nil {
		writeError(w, http.StatusNotFound, "integration not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id": item.ID, "kind": item.Kind, "display_name": item.DisplayName, "target_url": item.TargetURL,
		"allow_origin": item.AllowOrigin, "probe_mode": item.ProbeMode, "schedule": item.Schedule,
		"status": item.Status, "created_at": item.CreatedAt, "updated_at": item.UpdatedAt,
	})
}

func (e *Env) handleIntegrationProbes(w http.ResponseWriter, r *http.Request, workspaceSlug, integrationID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if _, err := store.GetIntegrationInWorkspace(e.DB, workspace.ID, integrationID); err != nil {
		writeError(w, http.StatusNotFound, "integration not found")
		return
	}
	items, err := store.ListProbeRunsForIntegration(e.DB, workspace.ID, integrationID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "probe history unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (e *Env) handleProbeStatus(w http.ResponseWriter, r *http.Request, workspaceSlug, probeID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	item, err := store.GetProbeRunForWorkspace(e.DB, workspace.ID, probeID)
	if err != nil {
		writeError(w, http.StatusNotFound, "probe not found")
		return
	}
	writeJSON(w, http.StatusOK, item)
}
