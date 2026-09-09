package integrations

import (
	"database/sql"
	"path/filepath"
	"strings"
	"time"

	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/domain"
	"github.com/wayne/vuln_test/internal/jobs"
	"github.com/wayne/vuln_test/internal/runtime"
	"github.com/wayne/vuln_test/internal/store"
)

func RunProbe(db *sql.DB, cfg config.Config, workspaceSlug, requestedBy, targetURL, probeMode string) (domain.ProbeRun, error) {
	integration, err := store.GetIntegrationForWorkspace(db, workspaceSlug)
	if err != nil {
		return domain.ProbeRun{}, err
	}
	body, err := FetchURL(targetURL)
	if err != nil {
		body = err.Error()
	}
	probe := domain.ProbeRun{
		ID:            "probe-" + time.Now().UTC().Format("20060102150405.000000000"),
		IntegrationID: integration.ID,
		WorkspaceID:   integration.WorkspaceID,
		RequestedBy:   requestedBy,
		ProbeMode:     probeMode,
		TargetURL:     targetURL,
		ResultSummary: body,
		EvidenceKey:   jobs.EvidenceKey("probe", "probe-"+time.Now().UTC().Format("20060102150405")+".txt"),
		Status:        "completed",
	}
	if err := runtime.WriteBusinessFile(cfg, filepath.Join(cfg.DataRoot, probe.EvidenceKey), strings.NewReader(body)); err != nil {
		return domain.ProbeRun{}, err
	}
	if err := store.CreateProbeRun(db, probe); err != nil {
		return domain.ProbeRun{}, err
	}
	return probe, nil
}
