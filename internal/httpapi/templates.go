package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
	templatesvc "github.com/weizn11/atlas-local-docs/internal/templates"
	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
)

func (e *Env) handleTemplatePreview(w http.ResponseWriter, r *http.Request, workspaceSlug, templateID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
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
		WorkspaceSlug: workspaceSlug, TemplateId: templateID, DocumentId: req.DocumentID, PreviewInputs: req.PreviewInputs,
	})
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "template preview could not be rendered")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"template_id": templateID, "document_id": req.DocumentID,
		"rendered": resp.GetRendered(), "warnings": resp.GetWarnings(),
	})
}

func (e *Env) handleCreateTemplate(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	req, ok := decodeTemplateRequest(w, r)
	if !ok {
		return
	}
	item := domain.Template{
		Name: req.Name, Engine: req.Engine, Entrypoint: "builtin/layout.tmpl",
		PartialRef: "partials/atlas-footer.txt", Content: req.Source, PreviewSource: req.Source,
		Kind: req.Kind, ParentID: req.parentID(), Status: "active",
	}
	item, err := templatesvc.CreateTemplate(e.DB, workspaceSlug, session.Membership.ID, item)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "template could not be created")
		return
	}
	writeJSON(w, http.StatusCreated, templateView(item))
}

func (e *Env) handleUpdateTemplate(w http.ResponseWriter, r *http.Request, workspaceSlug, templateID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	req, ok := decodeTemplateRequest(w, r)
	if !ok {
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	item, err := store.GetTemplateForWorkspace(e.DB, workspace.ID, templateID)
	if err != nil {
		writeError(w, http.StatusNotFound, "template not found")
		return
	}
	if req.Name != "" {
		item.Name = req.Name
	}
	if req.Engine != "" {
		item.Engine = req.Engine
	}
	if req.Kind != "" {
		item.Kind = req.Kind
	}
	if req.Source != "" {
		item.Content = req.Source
		item.PreviewSource = req.Source
	}
	if req.parentID() != "" {
		item.ParentID = req.parentID()
	}
	item, err = templatesvc.UpdateTemplate(e.DB, workspaceSlug, templateID, item)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "template could not be updated")
		return
	}
	writeJSON(w, http.StatusOK, templateView(item))
}

func templateView(item domain.Template) map[string]any {
	return map[string]any{
		"id": item.ID, "name": item.Name, "engine": item.Engine, "kind": item.Kind,
		"parent_template_id": item.ParentID, "source": item.Content, "partial_ref": item.PartialRef,
		"status": item.Status, "version": item.Version, "created_at": item.CreatedAt, "updated_at": item.UpdatedAt,
	}
}

type templateRequest struct {
	Name     string `json:"name"`
	Engine   string `json:"engine"`
	Kind     string `json:"kind"`
	Parent   string `json:"parent_template_id"`
	ParentID string `json:"parent_id"`
	Source   string `json:"source"`
}

func (r templateRequest) parentID() string {
	if r.Parent != "" {
		return r.Parent
	}
	return r.ParentID
}

func decodeTemplateRequest(w http.ResponseWriter, r *http.Request) (templateRequest, bool) {
	var req templateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return req, false
	}
	return req, true
}

func (e *Env) handleSaveTemplateAsset(w http.ResponseWriter, r *http.Request, workspaceSlug, templateID, alias string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	var req struct {
		SourceRef string `json:"source_ref"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SourceRef == "" {
		writeError(w, http.StatusUnprocessableEntity, "source_ref is required")
		return
	}
	item, err := templatesvc.SaveAsset(e.DB, workspaceSlug, templateID, alias, session.Membership.ID, req.SourceRef)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "asset could not be saved")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (e *Env) handlePublishTemplatePackage(w http.ResponseWriter, r *http.Request, workspaceSlug, packageID string) {
	session, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor")
	if !ok {
		return
	}
	var req struct {
		ReleaseName string `json:"release_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ReleaseName == "" {
		writeError(w, http.StatusUnprocessableEntity, "release_name is required")
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	if _, err := store.GetTemplatePackageForWorkspace(e.DB, workspace.ID, packageID); err != nil {
		writeError(w, http.StatusNotFound, "template package not found")
		return
	}
	job, err := e.createJob(workspace.ID, session.Membership.ID, domain.JobKindTemplatePublish, map[string]any{"package_id": packageID, "release_name": req.ReleaseName})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "publication could not be scheduled")
		return
	}
	if !e.dispatchJob(w, r, workspaceSlug, job.ID) {
		return
	}
	writeJSON(w, http.StatusAccepted, e.jobView(job, workspaceSlug))
}
