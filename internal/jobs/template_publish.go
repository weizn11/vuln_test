package jobs

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
	"github.com/weizn11/atlas-local-docs/internal/templates"
)

func (p *Processor) processTemplatePublish(ctx context.Context, job domain.ProcessingJob) (jobOutput, error) {
	var payload TemplatePublishPayload
	if err := decodePayload(job.Payload, &payload); err != nil {
		return jobOutput{}, err
	}
	if err := requireValue("package_id", payload.PackageID); err != nil {
		return jobOutput{}, err
	}
	if err := requireValue("release_name", payload.ReleaseName); err != nil {
		return jobOutput{}, err
	}
	if _, err := store.GetTemplatePackageForWorkspace(p.db, job.WorkspaceID, payload.PackageID); err != nil {
		return jobOutput{}, fmt.Errorf("load template package: %w", err)
	}
	kind, content, contentType, err := publishPackage(ctx, p, job, payload)
	if err != nil {
		return jobOutput{}, err
	}
	if contentType == "" {
		contentType = "text/plain; charset=utf-8"
	}
	return jobOutput{
		resourceID: payload.PackageID,
		summary:    "template package published",
		packageID:  payload.PackageID,
		artifact: &artifactOutput{
			storageKey: filepath.Join("storage", "artifacts", job.ID, "release"+artifactExtension(payload.ReleaseName, "txt")),
			name:       payload.ReleaseName, kind: kind, contentType: contentType, content: content,
		},
	}, nil
}

func publishPackage(ctx context.Context, p *Processor, job domain.ProcessingJob, payload TemplatePublishPayload) (string, []byte, string, error) {
	return templates.PublishPackage(ctx, p.db, p.cfg, job, payload.PackageID, payload.ReleaseName)
}
