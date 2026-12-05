package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/auditlog"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/eventbus"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func (e *Env) handleDocuments(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	var (
		items any
		err   error
	)
	if q := r.URL.Query().Get("q"); q != "" {
		items, err = store.SearchDocuments(e.DB, workspaceSlug, q)
	} else {
		items, err = store.ListDocuments(e.DB, workspaceSlug)
	}
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "document search could not be completed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (e *Env) handleDocumentDetail(w http.ResponseWriter, r *http.Request, workspaceSlug, documentID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	item, err := store.GetDocument(e.DB, workspaceSlug, documentID)
	if err != nil {
		writeError(w, http.StatusNotFound, "document not found")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (e *Env) handleCreateDocument(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	session := sessionFromContext(r.Context())
	var req struct {
		Slug       string `json:"slug"`
		Title      string `json:"title"`
		BodySource string `json:"body_source"`
		TemplateID string `json:"template_id"`
		Visibility string `json:"visibility"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Slug == "" || req.Title == "" {
		writeError(w, http.StatusUnprocessableEntity, "slug and title are required")
		return
	}
	role, err := e.Policies.Role(session.User.ID, workspaceSlug)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace not found")
		return
	}
	if role != "owner" && role != "editor" {
		writeError(w, http.StatusForbidden, "insufficient workspace role")
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	membership, err := store.MembershipForWorkspace(e.DB, session.User.ID, workspaceSlug)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace not found")
		return
	}
	item := domain.Document{
		ID: resourceID("doc"), WorkspaceID: workspace.ID, Slug: req.Slug, Title: req.Title,
		BodySource: req.BodySource, TemplateID: req.TemplateID, OwnerMembershipID: membership.ID,
		Visibility: req.Visibility, Status: "draft", Version: 1,
	}
	if err := store.CreateDocument(e.DB, item); err != nil {
		writeError(w, http.StatusConflict, "document could not be created")
		return
	}
	_ = auditlog.NewService(e.DB).Record(r.Context(), auditlog.Event{
		WorkspaceID: workspace.ID, ActorMembershipID: membership.ID, Action: "document.created",
		ResourceID: item.ID, Detail: item.Title,
	})
	eventbus.Default().PublishContext(r.Context(), eventbus.Event{
		Topic: "document.created", WorkspaceID: workspace.ID, DocumentID: item.ID, ActorID: session.User.ID,
		Data: map[string]any{
			"title": item.Title, "slug": item.Slug, "status": item.Status,
			"visibility": item.Visibility, "created_at": time.Now().UTC().Format(time.RFC3339),
		},
	})
	item.WorkspaceSlug = workspaceSlug
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleUpdateDocument(w http.ResponseWriter, r *http.Request, workspaceSlug, documentID string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner", "editor"); !ok {
		return
	}
	var req struct {
		Title      *string `json:"title"`
		BodySource *string `json:"body_source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	workspace, _ := store.WorkspaceBySlug(e.DB, workspaceSlug)
	item, err := store.GetDocumentForWorkspace(e.DB, workspace.ID, documentID)
	if err != nil {
		writeError(w, http.StatusNotFound, "document not found")
		return
	}
	if req.Title != nil {
		if *req.Title == "" {
			writeError(w, http.StatusUnprocessableEntity, "title cannot be empty")
			return
		}
		item.Title = *req.Title
	}
	if req.BodySource != nil {
		item.BodySource = *req.BodySource
	}
	item, err = store.UpdateDocumentForWorkspace(e.DB, workspace.ID, documentID, item.Title, item.BodySource)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "document could not be updated")
		return
	}
	writeJSON(w, http.StatusOK, item)
}
