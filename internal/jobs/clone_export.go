package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func (p *Processor) processExportClone(ctx context.Context, job domain.ProcessingJob) (jobOutput, error) {
	var payload ExportClonePayload
	if err := decodePayload(job.Payload, &payload); err != nil {
		return jobOutput{}, err
	}
	if err := requireValue("share_grant_id", payload.ShareGrantID); err != nil {
		return jobOutput{}, err
	}
	if err := requireValue("source_job_id", payload.SourceJobID); err != nil {
		return jobOutput{}, err
	}
	if job.RequestedBy == "" {
		return jobOutput{}, errors.New("clone requester is required")
	}
	var workspaceStatus string
	if err := p.db.QueryRowContext(ctx, `select status from workspaces where id = ?`, job.WorkspaceID).Scan(&workspaceStatus); err != nil {
		return jobOutput{}, fmt.Errorf("load clone workspace: %w", err)
	}
	if workspaceStatus != "active" {
		return jobOutput{}, errors.New("clone workspace is not active")
	}
	grant, err := store.GetShareGrant(p.db, payload.ShareGrantID)
	if err != nil {
		return jobOutput{}, fmt.Errorf("load share grant: %w", err)
	}
	if grant.Status != "active" || !grant.AllowClone || !validShareExpiry(grant.ExpiresAt, time.Now().UTC()) {
		return jobOutput{}, errors.New("share grant is not active for cloning")
	}
	source, err := store.GetExportJob(p.db, payload.SourceJobID)
	if err != nil {
		return jobOutput{}, fmt.Errorf("load source export: %w", err)
	}
	if source.Status != "completed" {
		return jobOutput{}, errors.New("source export is not complete")
	}
	clone, loadErr := store.GetExportJobForWorkspace(p.db, job.WorkspaceID, job.ID)
	if loadErr == nil {
		if clone.SourceJobID != payload.SourceJobID || clone.ShareGrantID != payload.ShareGrantID {
			return jobOutput{}, errors.New("clone request does not match its job")
		}
	} else if !errors.Is(loadErr, sql.ErrNoRows) {
		return jobOutput{}, fmt.Errorf("load clone request: %w", loadErr)
	}
	content, contentType, err := p.readSourceArtifact(payload.SourceJobID)
	if err != nil {
		return jobOutput{}, err
	}
	format := payload.Format
	if format == "" {
		format = source.Format
	}
	if contentType == "" {
		contentType = contentTypeForFormat(format)
	}
	outputName := payload.OutputName
	if outputName == "" {
		outputName = "cloned-" + job.ID + artifactExtension("", format)
	}
	return jobOutput{
		resourceID:   source.ID,
		summary:      "export cloned",
		exportResult: true,
		result:       map[string]any{"profile_name": payload.ProfileName},
		artifact: &artifactOutput{
			storageKey: filepath.Join("exports", job.ID+artifactExtension(outputName, format)),
			name:       outputName, kind: "export", contentType: contentType, content: content,
		},
	}, nil
}

func (p *Processor) readSourceArtifact(sourceJobID string) ([]byte, string, error) {
	legacy, err := store.GetExportArtifactByJob(p.db, sourceJobID)
	if err == nil {
		content, readErr := runtime.ReadFile(filepath.Join(p.cfg.DataRoot, legacy.StorageKey))
		return content, legacy.ContentType, readErr
	}
	artifacts, err := store.ListArtifactsByJob(p.db, sourceJobID)
	if err != nil {
		return nil, "", err
	}
	if len(artifacts) == 0 {
		return nil, "", errors.New("source artifact not found")
	}
	content, err := runtime.ReadFile(filepath.Join(p.cfg.DataRoot, artifacts[len(artifacts)-1].StorageKey))
	return content, artifacts[len(artifacts)-1].ContentType, err
}

func validShareExpiry(expiresAt string, now time.Time) bool {
	if expiresAt == "" {
		return true
	}
	expires, err := time.Parse(time.RFC3339, expiresAt)
	return err == nil && now.Before(expires)
}
