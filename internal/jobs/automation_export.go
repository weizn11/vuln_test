package jobs

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/weizn11/atlas-local-docs/internal/automation/renderconfig"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/registry"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func (p *Processor) processAutomationExport(ctx context.Context, job domain.ProcessingJob) (jobOutput, error) {
	storedJob, err := store.GetProcessingJob(p.db, job.ID)
	if err != nil {
		return jobOutput{}, fmt.Errorf("reload automation job: %w", err)
	}
	if storedJob.WorkspaceID != job.WorkspaceID || storedJob.Kind != domain.JobKindAutomationRender {
		return jobOutput{}, fmt.Errorf("automation job identity does not match its workspace or kind")
	}
	job = storedJob
	var payload AutomationRenderPayload
	if err := decodePayload(job.Payload, &payload); err != nil {
		return jobOutput{}, err
	}
	if err := requireValue("document_id", payload.DocumentID); err != nil {
		return jobOutput{}, err
	}
	if payload.Category != "delivery" && payload.Category != "review" {
		return jobOutput{}, fmt.Errorf("automation category must be delivery or review")
	}
	document, err := store.GetDocumentForWorkspace(p.db, job.WorkspaceID, payload.DocumentID)
	if err != nil {
		return jobOutput{}, fmt.Errorf("load automation document: %w", err)
	}
	strict := payload.Category == "review" || payload.Strict
	settings, err := renderconfig.Resolve(ctx, p.db, job.WorkspaceID, document.ID, payload.Category, strict)
	if err != nil {
		return jobOutput{}, err
	}
	engine, err := registry.Resolve(settings.Driver)
	if err != nil {
		return jobOutput{}, err
	}
	content, err := engine.Render(ctx, p.cfg, document, settings)
	if err != nil {
		return jobOutput{}, fmt.Errorf("render automation artifact: %w", err)
	}
	name := payload.Category + "-" + document.Slug + ".txt"
	return jobOutput{
		resourceID: document.ID,
		summary:    "automation render generated",
		result: map[string]any{
			"document_id": document.ID,
			"category":    payload.Category,
			"strict":      strict,
			"driver":      settings.Driver,
			"use_sandbox": settings.UseSandbox,
		},
		artifact: &artifactOutput{
			storageKey:  filepath.Join("exports", job.ID+"-automation.txt"),
			name:        name,
			kind:        "automation",
			contentType: contentTypeForFormat("txt"),
			content:     content,
		},
	}, nil
}
