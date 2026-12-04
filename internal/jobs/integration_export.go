package jobs

import (
	"context"
	"fmt"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/integrations"
)

func (p *Processor) processIntegrationProbe(ctx context.Context, job domain.ProcessingJob) (jobOutput, error) {
	var payload IntegrationProbePayload
	if err := decodePayload(job.Payload, &payload); err != nil {
		return jobOutput{}, err
	}
	if err := requireValue("integration_id", payload.IntegrationID); err != nil {
		return jobOutput{}, err
	}
	probe, err := integrations.RunScheduledProbe(ctx, p.db, p.cfg, job.WorkspaceID, job.ID, job.RequestedBy, payload.IntegrationID, payload.ProbeMode)
	if err != nil {
		return jobOutput{}, fmt.Errorf("run integration probe: %w", err)
	}
	return jobOutput{
		resourceID: probe.ID,
		summary:    "integration probe recorded",
		resultKey:  probe.EvidenceKey,
		result: map[string]any{
			"probe_id": probe.ID, "integration_id": probe.IntegrationID,
			"status": probe.Status, "result_summary": probe.ResultSummary,
			"response_status": probe.ResponseStatus,
		},
	}, nil
}
