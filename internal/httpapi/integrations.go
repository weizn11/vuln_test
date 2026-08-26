package httpapi

import (
	"encoding/json"
	"net/http"

	processingv1 "github.com/wayne/vuln_test/proto/processing/v1"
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
	resp, err := e.GRPC.Probe.RunProbe(ctx, &processingv1.RunProbeRequest{
		WorkspaceSlug: workspaceSlug,
		TargetUrl:     req.TargetURL,
		ProbeMode:     req.ProbeMode,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":             resp.GetProbeId(),
		"status":         resp.GetStatus(),
		"result_summary": resp.GetResultSummary(),
		"evidence_key":   resp.GetEvidenceKey(),
	})
}
