package httpapi

import (
	"encoding/json"
	"net/http"

	processingv1 "github.com/wayne/vuln_test/proto/processing/v1"
)

func (e *Env) handleTemplatePreview(w http.ResponseWriter, r *http.Request, workspaceSlug, templateID string) {
	var req struct {
		DocumentID    string            `json:"document_id"`
		PreviewInputs map[string]string `json:"preview_inputs"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	ctx, cancel := e.GRPC.InternalContext(r.Context())
	defer cancel()
	resp, err := e.GRPC.Preview.RenderPreview(ctx, &processingv1.RenderPreviewRequest{
		WorkspaceSlug: workspaceSlug,
		TemplateId:    templateID,
		DocumentId:    req.DocumentID,
		PreviewInputs: req.PreviewInputs,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"template_id": templateID,
		"document_id": req.DocumentID,
		"rendered":    resp.GetRendered(),
		"warnings":    resp.GetWarnings(),
	})
}
