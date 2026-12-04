package jobs

import (
	"context"
	"fmt"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	importsvc "github.com/weizn11/atlas-local-docs/internal/imports"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func (p *Processor) processImportBatch(ctx context.Context, job domain.ProcessingJob) (jobOutput, error) {
	var payload ImportProcessPayload
	if err := decodePayload(job.Payload, &payload); err != nil {
		return jobOutput{}, err
	}
	if err := requireValue("batch_id", payload.BatchID); err != nil {
		return jobOutput{}, err
	}
	if err := ctx.Err(); err != nil {
		return jobOutput{}, err
	}
	persisted, err := store.GetImportBatch(p.db, payload.BatchID)
	if err != nil {
		return jobOutput{}, err
	}
	if persisted.WorkspaceID != job.WorkspaceID {
		return jobOutput{}, fmt.Errorf("import batch does not belong to workspace")
	}
	batch, err := importsvc.ProcessBatch(p.db, p.cfg, payload.BatchID)
	if err != nil {
		return jobOutput{}, fmt.Errorf("process import batch: %w", err)
	}
	return jobOutput{
		resourceID: batch.ID,
		summary:    "import completed",
		result: map[string]any{
			"batch_id":     batch.ID,
			"status":       batch.Status,
			"resource_ids": batch.Manifest["resource_ids"],
		},
	}, nil
}
