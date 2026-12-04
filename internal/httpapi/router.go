package httpapi

import (
	"database/sql"
	"net/http"
	"strings"

	authsvc "github.com/weizn11/atlas-local-docs/internal/auth"
	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/grpcapi"
)

type Env struct {
	Config   config.Config
	DB       *sql.DB
	GRPC     *grpcapi.Client
	Auth     *authsvc.Service
	Policies *authsvc.PolicyCache
}

func NewRouter(cfg config.Config, db *sql.DB, grpcClient *grpcapi.Client) http.Handler {
	env := &Env{Config: cfg, DB: db, GRPC: grpcClient, Auth: authsvc.NewService(db), Policies: authsvc.NewPolicyCache(db)}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/system/about", env.handleAbout)
	mux.HandleFunc("/api/session/login", env.handleLogin)
	mux.HandleFunc("/api/session/logout", env.requireSession(env.handleLogout))
	mux.HandleFunc("/api/session", env.requireSession(env.handleSession))
	mux.HandleFunc("/api/invitations/accept", env.requireSession(env.handleAcceptInvitation))
	mux.HandleFunc("/api/workspaces", env.requireSession(env.handleWorkspaces))
	mux.HandleFunc("/api/workspaces/", env.routeWorkspaceSubpaths)
	return mux
}

func (e *Env) routeWorkspaceSubpaths(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/workspaces/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}
	workspaceSlug := parts[0]
	protect := func(handler http.HandlerFunc) http.HandlerFunc { return e.requireSession(handler) }
	switch {
	case len(parts) == 2 && parts[1] == "documents" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleDocuments(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "documents" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateDocument(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "documents" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleDocumentDetail(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 3 && parts[1] == "documents" && r.Method == http.MethodPatch:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleUpdateDocument(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 2 && parts[1] == "attachments" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleUploadAttachment(w, r, workspaceSlug) })(w, r)
	case len(parts) == 4 && parts[1] == "attachments" && parts[3] == "download" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleDownloadAttachment(w, r, workspaceSlug, parts[2])
		})(w, r)
	case len(parts) == 2 && parts[1] == "templates" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateTemplate(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "templates" && r.Method == http.MethodPut:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleUpdateTemplate(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 4 && parts[1] == "templates" && parts[3] == "preview" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleTemplatePreview(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 5 && parts[1] == "templates" && parts[3] == "assets" && r.Method == http.MethodPut:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleSaveTemplateAsset(w, r, workspaceSlug, parts[2], parts[4])
		})(w, r)
	case len(parts) == 4 && parts[1] == "template-packages" && parts[3] == "publish" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handlePublishTemplatePackage(w, r, workspaceSlug, parts[2])
		})(w, r)
	case len(parts) == 2 && parts[1] == "imports" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateImport(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "imports" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleImportStatus(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 3 && parts[1] == "exports" && parts[2] == "clone" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCloneExport(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "exports" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateExport(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "exports" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleExportStatus(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 4 && parts[1] == "exports" && parts[3] == "download" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleDownloadExport(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 4 && parts[1] == "exports" && parts[3] == "shares" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateShare(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 2 && parts[1] == "reports" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateReport(w, r, workspaceSlug) })(w, r)
	case len(parts) == 4 && parts[1] == "reports" && parts[3] == "exports" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleRenderReport(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 2 && parts[1] == "integrations" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateIntegration(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "integrations" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleIntegrationDetail(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 3 && parts[1] == "integrations" && parts[2] == "probe" && r.Method == http.MethodPost:
		e.handleProbeIntegration(w, r, workspaceSlug)
	case len(parts) == 4 && parts[1] == "integrations" && parts[3] == "probes" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleIntegrationProbes(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 3 && parts[1] == "probes" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleProbeStatus(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 2 && parts[1] == "members" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleListMembers(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "members" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleGetMember(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 3 && parts[1] == "members" && r.Method == http.MethodPatch:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleUpdateMember(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 2 && parts[1] == "invitations" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateInvitation(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "processing-jobs" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleProcessingJobStatus(w, r, workspaceSlug, parts[2])
		})(w, r)
	case len(parts) == 4 && parts[1] == "artifacts" && parts[3] == "download" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleArtifactDownload(w, r, workspaceSlug, parts[2]) })(w, r)
	default:
		writeError(w, http.StatusNotFound, "route not found")
	}
}
