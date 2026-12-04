package integrations

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func RunProbe(db *sql.DB, cfg config.Config, workspaceSlug, requestedBy, targetURL, probeMode string) (domain.ProbeRun, error) {
	integration, err := store.GetIntegrationForWorkspace(db, workspaceSlug)
	if err != nil {
		return domain.ProbeRun{}, err
	}
	return executeProbe(context.Background(), db, cfg, integration, "", requestedBy, targetURL, probeMode, false)
}

// RunScheduledProbe reloads a registered integration and records its response.
func RunScheduledProbe(ctx context.Context, db *sql.DB, cfg config.Config, workspaceID, jobID, requestedBy, integrationID, probeMode string) (domain.ProbeRun, error) {
	integration, err := store.GetIntegrationInWorkspace(db, workspaceID, integrationID)
	if err != nil {
		return domain.ProbeRun{}, err
	}
	if integration.Status != "active" {
		return domain.ProbeRun{}, errors.New("integration is not active")
	}
	if probeMode == "" {
		probeMode = integration.ProbeMode
	}
	if probeMode == "" {
		probeMode = "summary"
	}
	return executeProbe(ctx, db, cfg, integration, jobID, requestedBy, integration.TargetURL, probeMode, true)
}

func executeProbe(ctx context.Context, db *sql.DB, cfg config.Config, integration domain.IntegrationEndpoint, jobID, requestedBy, targetURL, probeMode string, registered bool) (domain.ProbeRun, error) {
	if registered {
		if err := ValidateTarget(targetURL, integration.AllowOrigin); err != nil {
			return domain.ProbeRun{}, err
		}
	} else if _, err := parseHTTPURL(targetURL); err != nil {
		return domain.ProbeRun{}, err
	}
	probeID := "probe-" + uuid.NewString()
	startedAt := time.Now().UTC().Format(time.RFC3339)
	requestID := jobID
	if requestID == "" {
		requestID = probeID
	}
	body, responseStatus, fetchErr := fetch(ctx, targetURL, requestID)
	status := "completed"
	if fetchErr != nil {
		status = "failed"
		body = fetchErr.Error()
	}
	finishedAt := time.Now().UTC().Format(time.RFC3339)
	probe := domain.ProbeRun{
		ID: probeID, JobID: jobID, IntegrationID: integration.ID, WorkspaceID: integration.WorkspaceID,
		RequestedBy: requestedBy, ProbeMode: probeMode, TargetURL: targetURL,
		ResultSummary: body, ResponseStatus: responseStatus, EvidenceKey: evidenceKey("probe", probeID+".txt"),
		Status: status, CreatedAt: startedAt, StartedAt: startedAt, FinishedAt: finishedAt,
	}
	if err := runtime.WriteBusinessFile(cfg, filepath.Join(cfg.DataRoot, probe.EvidenceKey), strings.NewReader(body)); err != nil {
		return domain.ProbeRun{}, err
	}
	if err := store.CreateProbeRun(db, probe); err != nil {
		return domain.ProbeRun{}, err
	}
	return probe, nil
}

func evidenceKey(scope, fileName string) string {
	return filepath.Join("tmp", "evidence", scope, fileName)
}
