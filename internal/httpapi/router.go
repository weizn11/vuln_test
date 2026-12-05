package httpapi

import (
	"database/sql"
	"net/http"
	"net/url"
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
	if strings.Contains(r.URL.Path, "/operations/") {
		e.requireSession(func(w http.ResponseWriter, r *http.Request) {
			workspaceSlug := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/workspaces/"), "/")[0]
			if _, ok := e.authorizeWorkspace(w, r, workspaceSlug, "owner"); !ok {
				return
			}
			e.routeNormalizedWorkspaceSubpaths(w, r)
		})(w, r)
		return
	}
	e.routeNormalizedWorkspaceSubpaths(w, r)
}

func (e *Env) routeNormalizedWorkspaceSubpaths(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/workspaces/")
	if decoded, err := url.PathUnescape(path); err == nil {
		path = decoded
	}
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}
	workspaceSlug := parts[0]
	protect := func(handler http.HandlerFunc) http.HandlerFunc { return e.requireSession(handler) }
	switch {
	case len(parts) == 3 && parts[1] == "operations" && parts[2] == "audit-log" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleOperationAudit(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "operations" && parts[2] == "access-review" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleOperationAccessReview(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "documents" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleDocuments(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "documents" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateDocument(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "documents" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleDocumentDetail(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 3 && parts[1] == "documents" && r.Method == http.MethodPatch:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleUpdateDocument(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 4 && parts[1] == "documents" && parts[3] == "comments" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateComment(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 4 && parts[1] == "documents" && parts[3] == "comments" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleDocumentComments(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 4 && parts[1] == "comments" && parts[3] == "resolve" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleResolveComment(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 4 && parts[1] == "documents" && parts[3] == "versions" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleCaptureDocumentVersion(w, r, workspaceSlug, parts[2])
		})(w, r)
	case len(parts) == 4 && parts[1] == "documents" && parts[3] == "versions" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleDocumentVersions(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 5 && parts[1] == "documents" && parts[3] == "versions" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleDocumentVersion(w, r, workspaceSlug, parts[2], parts[4])
		})(w, r)
	case len(parts) == 4 && parts[1] == "documents" && parts[3] == "labels" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleUpdateDocumentLabel(w, r, workspaceSlug, parts[2])
		})(w, r)
	case len(parts) == 4 && parts[1] == "documents" && parts[3] == "publish" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handlePublishDocument(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 4 && parts[1] == "documents" && parts[3] == "publish-version" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handlePublishDocumentVersion(w, r, workspaceSlug, parts[2])
		})(w, r)
	case len(parts) == 2 && parts[1] == "release-requests" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateReleaseRequest(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "release-requests" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleGetReleaseRequest(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 4 && parts[1] == "release-requests" && parts[3] == "submit" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleSubmitReleaseRequest(w, r, workspaceSlug, parts[2])
		})(w, r)
	case len(parts) == 4 && parts[1] == "release-requests" && parts[3] == "approve" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleApproveReleaseRequest(w, r, workspaceSlug, parts[2])
		})(w, r)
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
	case len(parts) == 3 && parts[1] == "imports" && parts[2] == "stage" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleStageImport(w, r, workspaceSlug) })(w, r)
	case len(parts) == 4 && parts[1] == "imports" && parts[3] == "links" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleLinkStagedResource(w, r, workspaceSlug, parts[2])
		})(w, r)
	case len(parts) == 4 && parts[1] == "imports" && parts[3] == "finalize" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleFinalizeStagedImport(w, r, workspaceSlug, parts[2])
		})(w, r)
	case len(parts) == 4 && parts[1] == "imports" && parts[3] == "finalize-version" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleFinalizeStagedImportVersion(w, r, workspaceSlug, parts[2])
		})(w, r)
	case len(parts) == 3 && parts[1] == "imports" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleImportStatus(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 3 && parts[1] == "exports" && parts[2] == "batch-preview" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleBatchExportPreview(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "exports" && parts[2] == "reviewed-batch" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleReviewedBatchExport(w, r, workspaceSlug) })(w, r)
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
	case len(parts) == 2 && parts[1] == "folders" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateFolder(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "folders" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleFolders(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "manifest-signatures" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateManifestSignature(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "manifest-verifications" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleVerifyManifest(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "manifest-verifications" && parts[2] == "scoped" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleVerifyManifestScoped(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "manifest-verifications" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleManifestVerifications(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "usage-reports" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleIssueUsageReport(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "usage-ingestions" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleIngestUsageReport(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "usage-ingestions" && parts[2] == "deduplicated" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleIngestUsageReportDeduplicated(w, r, workspaceSlug)
		})(w, r)
	case len(parts) == 2 && parts[1] == "usage-summary" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleUsageSummary(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "network-summary" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleNetworkSummary(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "reviewed-network-summary" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleReviewedNetworkSummary(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "capacity-leases" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateCapacityLease(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "capacity-reservations" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateCapacityReservation(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "capacity" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCapacitySummary(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "events" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleWorkspaceEvents(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "events" && parts[2] == "review" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleWorkspaceEventReview(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "quotas" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleWorkspaceQuota(w, r, workspaceSlug) })(w, r)
	case len(parts) == 2 && parts[1] == "quota-reservations" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateQuotaReservation(w, r, workspaceSlug) })(w, r)
	case len(parts) == 4 && parts[1] == "quota-reservations" && parts[3] == "confirm" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleConfirmQuotaReservation(w, r, workspaceSlug, parts[2])
		})(w, r)
	case len(parts) == 2 && parts[1] == "quota-authorizations" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateQuotaAuthorization(w, r, workspaceSlug) })(w, r)
	case len(parts) == 4 && parts[1] == "quota-authorizations" && parts[3] == "confirm" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) {
			e.handleConfirmQuotaAuthorization(w, r, workspaceSlug, parts[2])
		})(w, r)
	case len(parts) == 2 && parts[1] == "reports" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateReport(w, r, workspaceSlug) })(w, r)
	case len(parts) == 4 && parts[1] == "reports" && parts[3] == "exports" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleRenderReport(w, r, workspaceSlug, parts[2]) })(w, r)
	case len(parts) == 2 && parts[1] == "delivery-receipts" && r.Method == http.MethodPost:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCreateDeliveryReceipt(w, r, workspaceSlug) })(w, r)
	case len(parts) == 3 && parts[1] == "callbacks" && parts[2] == "deliveries" && r.Method == http.MethodPost:
		e.handleDeliveryCallback(w, r, workspaceSlug)
	case len(parts) == 3 && parts[1] == "callbacks" && parts[2] == "shipments" && r.Method == http.MethodPost:
		e.handleShipmentCallback(w, r, workspaceSlug)
	case len(parts) == 3 && parts[1] == "callbacks" && r.Method == http.MethodGet:
		protect(func(w http.ResponseWriter, r *http.Request) { e.handleCallbackEvent(w, r, workspaceSlug, parts[2]) })(w, r)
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
