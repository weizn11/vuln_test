package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

const workerPollInterval = 100 * time.Millisecond

const (
	legacyDocumentExportKind = "document.export"
	legacyReportExportKind   = "report.export"
)

var workerJobKinds = []string{
	legacyDocumentExportKind,
	domain.JobKindExportArchive,
	legacyReportExportKind,
	domain.JobKindReportRender,
	domain.JobKindIntegrationProbe,
	domain.JobKindTemplatePublish,
	domain.JobKindExportClone,
	domain.JobKindImportProcess,
	domain.JobKindAutomationRender,
}

// Processor consumes persisted processing jobs and records their products.
type Processor struct {
	cfg      config.Config
	db       *sql.DB
	workerID string
	wake     chan struct{}
}

func NewProcessor(cfg config.Config, db *sql.DB) *Processor {
	return &Processor{
		cfg:      cfg,
		db:       db,
		workerID: "worker-" + uuid.NewString(),
		wake:     make(chan struct{}, 1),
	}
}

// Run consumes queued work until the application context is cancelled.
func (p *Processor) Run(ctx context.Context) {
	ticker := time.NewTicker(workerPollInterval)
	defer ticker.Stop()
	for {
		p.consumeReady(ctx)
		select {
		case <-ctx.Done():
			return
		case <-p.wake:
		case <-ticker.C:
		}
	}
}

func (p *Processor) consumeReady(ctx context.Context) {
	for ctx.Err() == nil {
		item, err := store.ClaimNextOutboxItem(p.db, storeNow())
		if err == nil {
			job, claimErr := store.ClaimProcessingJob(p.db, item.JobID, p.workerID, storeNow())
			if claimErr != nil {
				_ = store.UpdateOutboxItemStatus(p.db, item.JobID, "failed")
				continue
			}
			processErr := p.execute(ctx, job)
			if processErr == nil {
				_ = store.UpdateOutboxItemStatus(p.db, item.JobID, "completed")
			} else {
				_ = store.UpdateOutboxItemStatus(p.db, item.JobID, "failed")
			}
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return
		}

		// 旧的内部调用方可能只创建任务；新 HTTP 流程会先写持久化 Outbox。
		job, err := store.ClaimNextProcessingJobOfKinds(p.db, p.workerID, storeNow(), workerJobKinds...)
		if errors.Is(err, sql.ErrNoRows) {
			return
		}
		if err != nil {
			return
		}
		_ = p.execute(ctx, job)
	}
}

func (p *Processor) execute(ctx context.Context, job domain.ProcessingJob) error {
	output, processErr := p.process(ctx, job)
	if processErr == nil {
		processErr = commitJobOutput(p.db, p.cfg, job, output)
	}
	if processErr != nil {
		_ = failProcessingJob(p.db, job, processErr)
	}
	return processErr
}

// DispatchJob validates a persisted reference and wakes the background consumer.
func (p *Processor) DispatchJob(ctx context.Context, jobID, workspaceSlug string) error {
	if err := requireValue("job_id", jobID); err != nil {
		return err
	}
	workspace, err := store.WorkspaceBySlug(p.db, workspaceSlug)
	if err != nil {
		return fmt.Errorf("resolve workspace: %w", err)
	}
	job, err := store.GetProcessingJob(p.db, jobID)
	if err != nil {
		return fmt.Errorf("load processing job: %w", err)
	}
	if job.WorkspaceID != workspace.ID {
		return errors.New("processing job does not belong to workspace")
	}
	if !supportsWorkerKind(job.Kind) {
		return fmt.Errorf("job kind %q uses another processing path", job.Kind)
	}
	switch job.Status {
	case "queued":
		now := storeNow()
		if _, err := p.db.ExecContext(ctx, `update processing_jobs set available_at = ?, updated_at = ? where id = ? and status = 'queued'`, now, now, job.ID); err != nil {
			return fmt.Errorf("mark processing job available: %w", err)
		}
		select {
		case p.wake <- struct{}{}:
		default:
		}
		return nil
	case "running", "completed":
		return nil
	default:
		return fmt.Errorf("processing job is %s", job.Status)
	}
}

func supportsWorkerKind(kind string) bool {
	for _, candidate := range workerJobKinds {
		if kind == candidate {
			return true
		}
	}
	return false
}

func (p *Processor) process(ctx context.Context, job domain.ProcessingJob) (jobOutput, error) {
	switch job.Kind {
	case legacyDocumentExportKind, domain.JobKindExportArchive:
		return p.processDocumentExport(ctx, job)
	case legacyReportExportKind, domain.JobKindReportRender:
		return p.processReportExport(ctx, job)
	case domain.JobKindIntegrationProbe:
		return p.processIntegrationProbe(ctx, job)
	case domain.JobKindTemplatePublish:
		return p.processTemplatePublish(ctx, job)
	case domain.JobKindExportClone:
		return p.processExportClone(ctx, job)
	case domain.JobKindImportProcess:
		return p.processImportBatch(ctx, job)
	case domain.JobKindAutomationRender:
		return p.processAutomationExport(ctx, job)
	default:
		return jobOutput{}, fmt.Errorf("unsupported job kind %q", job.Kind)
	}
}
