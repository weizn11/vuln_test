package httpapi

import (
	"database/sql"
	"net/http"
	"strings"

	authsvc "github.com/wayne/vuln_test/internal/auth"
	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/grpcapi"
)

type Env struct {
	Config config.Config
	DB     *sql.DB
	GRPC   *grpcapi.Client
	Auth   *authsvc.Service
}

func NewRouter(cfg config.Config, db *sql.DB, grpcClient *grpcapi.Client) http.Handler {
	env := &Env{
		Config: cfg,
		DB:     db,
		GRPC:   grpcClient,
		Auth:   authsvc.NewService(db),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/system/about", env.handleAbout)
	mux.HandleFunc("/api/session/login", env.handleLogin)
	mux.HandleFunc("/api/session/logout", env.requireSession(env.handleLogout))
	mux.HandleFunc("/api/session", env.requireSession(env.handleSession))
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
	switch {
	case len(parts) == 2 && parts[1] == "documents" && r.Method == http.MethodGet:
		e.requireSession(func(w http.ResponseWriter, r *http.Request) { e.handleDocuments(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "documents" && r.Method == http.MethodGet:
		e.requireSession(func(w http.ResponseWriter, r *http.Request) { e.handleDocumentDetail(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 2 && parts[1] == "attachments" && r.Method == http.MethodPost:
		e.requireSession(func(w http.ResponseWriter, r *http.Request) { e.handleUploadAttachment(w, r, workspaceSlug) })(w, r)
	case len(parts) == 4 && parts[1] == "attachments" && parts[3] == "download" && r.Method == http.MethodGet:
		e.requireSession(func(w http.ResponseWriter, r *http.Request) { e.handleDownloadAttachment(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 4 && parts[1] == "templates" && parts[3] == "preview" && r.Method == http.MethodPost:
		e.requireSession(func(w http.ResponseWriter, r *http.Request) { e.handleTemplatePreview(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 2 && parts[1] == "imports" && r.Method == http.MethodPost:
		e.requireSession(func(w http.ResponseWriter, r *http.Request) { e.handleCreateImport(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "imports" && r.Method == http.MethodGet:
		e.requireSession(func(w http.ResponseWriter, r *http.Request) { e.handleImportStatus(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 2 && parts[1] == "exports" && r.Method == http.MethodPost:
		e.requireSession(func(w http.ResponseWriter, r *http.Request) { e.handleCreateExport(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "exports" && r.Method == http.MethodGet:
		e.requireSession(func(w http.ResponseWriter, r *http.Request) { e.handleExportStatus(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 4 && parts[1] == "exports" && parts[3] == "download" && r.Method == http.MethodGet:
		e.requireSession(func(w http.ResponseWriter, r *http.Request) { e.handleDownloadExport(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 3 && parts[1] == "integrations" && parts[2] == "probe" && r.Method == http.MethodPost:
		e.handleProbeIntegration(w, r, workspaceSlug)
	case len(parts) == 3 && parts[1] == "members" && r.Method == http.MethodPatch:
		e.requireSession(func(w http.ResponseWriter, r *http.Request) { e.handleUpdateMember(w, r, workspaceSlug, parts[2]) })(w, r)
	default:
		writeError(w, http.StatusNotFound, "route not found")
	}
}
