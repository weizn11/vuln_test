package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func (e *Env) handleCreateReport(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	var req struct {
		Name    string                `json:"name"`
		Filters []domain.ReportFilter `json:"filters"`
		Format  string                `json:"format"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Name == "" || len(req.Filters) == 0 {
		writeError(w, http.StatusUnprocessableEntity, "name and filters are required")
		return
	}
	for _, filter := range req.Filters {
		if filter.Field != "title" && filter.Field != "slug" && filter.Field != "body_source" {
			writeError(w, http.StatusUnprocessableEntity, "unsupported report field")
			return
		}
		if filter.Operator != "contains" && filter.Operator != "equals" {
			writeError(w, http.StatusUnprocessableEntity, "unsupported report operator")
			return
		}
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if req.Format == "" {
		req.Format = "csv"
	}
	item := domain.SavedReport{
		ID: resourceID("report"), WorkspaceID: workspace.ID, Name: req.Name, CreatedBy: session.Membership.ID,
		Filter: map[string]any{"filters": req.Filters}, Filters: req.Filters, Format: req.Format,
		Status: "active", Version: 1,
	}
	if err := store.CreateSavedReport(e.DB, item); err != nil {
		writeError(w, http.StatusConflict, "report could not be saved")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleRenderReport(w http.ResponseWriter, r *http.Request, workspaceSlug, reportID string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	var req struct {
		Format      string `json:"format"`
		ProfileName string `json:"profile_name"`
		OutputName  string `json:"output_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if _, err := store.GetSavedReportForWorkspace(e.DB, workspace.ID, reportID); err != nil {
		writeError(w, http.StatusNotFound, "report not found")
		return
	}
	if req.Format == "" {
		req.Format = "csv"
	}
	if req.ProfileName == "" {
		req.ProfileName = "portable"
	}
	if req.OutputName == "" {
		req.OutputName = "report.csv"
	}
	payload := map[string]any{"report_id": reportID, "format": req.Format, "profile_name": req.ProfileName, "output_name": req.OutputName}
	job, err := e.createJob(workspace.ID, session.Membership.ID, domain.JobKindReportRender, payload)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "report export could not be scheduled")
		return
	}
	if err := e.createExportRecord(job, session.Membership.ID, "", req.Format, req.ProfileName, req.OutputName, payload); err != nil {
		writeError(w, http.StatusInternalServerError, "report export could not be registered")
		return
	}
	if !e.dispatchJob(w, r, workspaceSlug, job.ID) {
		return
	}
	writeJSON(w, http.StatusAccepted, e.jobView(job, workspaceSlug))
}
