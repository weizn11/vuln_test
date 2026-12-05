package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/usage"
)

type issueUsageReportRequest struct {
	ReportID  string `json:"report_id"`
	Quantity  uint64 `json:"quantity"`
	Reference string `json:"reference"`
}

type ingestUsageReportRequest struct {
	ReportID  string `json:"report_id"`
	Quantity  uint64 `json:"quantity"`
	Reference string `json:"reference"`
	Signature string `json:"signature"`
}

func (e *Env) handleIssueUsageReport(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	var req issueUsageReportRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	report, err := usage.NewService(e.DB, e.Config.IntegrationBootstrapSecret).Issue(
		workspaceSlug, req.ReportID, req.Quantity, req.Reference,
	)
	if err != nil {
		writeUsageError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, report)
}

func (e *Env) handleIngestUsageReport(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	e.ingestUsageReport(w, r, workspaceSlug, false)
}

func (e *Env) handleIngestUsageReportDeduplicated(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	e.ingestUsageReport(w, r, workspaceSlug, true)
}

func (e *Env) ingestUsageReport(w http.ResponseWriter, r *http.Request, workspaceSlug string, deduplicated bool) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	var req ingestUsageReportRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	service := usage.NewService(e.DB, e.Config.IntegrationBootstrapSecret)
	var record usage.Record
	var err error
	if deduplicated {
		record, err = service.IngestDeduplicated(workspaceSlug, req.ReportID, req.Quantity, req.Reference, req.Signature)
	} else {
		record, err = service.Ingest(workspaceSlug, req.ReportID, req.Quantity, req.Reference, req.Signature)
	}
	if err != nil {
		writeUsageError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, record)
}

func (e *Env) handleUsageSummary(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	summary, err := usage.NewService(e.DB, e.Config.IntegrationBootstrapSecret).Summary(workspaceSlug)
	if err != nil {
		writeUsageError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func writeUsageError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, usage.ErrConflict):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, usage.ErrInvalidSignature):
		writeError(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, usage.ErrInvalidInput):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, usage.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusServiceUnavailable, "usage service unavailable")
	}
}
