package batch

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

type storePolicyEvaluator struct {
	db *sql.DB
}

func (e storePolicyEvaluator) ProcessingJob(ctx context.Context, workspaceSlug, sourceJobID string) (domain.ProcessingJob, error) {
	if err := ctx.Err(); err != nil {
		return domain.ProcessingJob{}, err
	}
	workspace, err := store.WorkspaceBySlug(e.db, workspaceSlug)
	if err != nil {
		return domain.ProcessingJob{}, err
	}
	job, err := store.GetProcessingJobForWorkspace(e.db, workspace.ID, sourceJobID)
	if err != nil {
		return domain.ProcessingJob{}, err
	}
	if job.WorkspaceID != workspace.ID {
		return domain.ProcessingJob{}, fmt.Errorf("%w: source job workspace is inconsistent", ErrInvalidRequest)
	}
	return job, nil
}
