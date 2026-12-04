package jobs

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

type artifactOutput struct {
	storageKey  string
	name        string
	kind        string
	contentType string
	content     []byte
}

type jobOutput struct {
	resourceID   string
	summary      string
	resultKey    string
	result       map[string]any
	artifact     *artifactOutput
	exportResult bool
	packageID    string
}

func commitJobOutput(db *sql.DB, cfg config.Config, job domain.ProcessingJob, output jobOutput) error {
	result := map[string]any{}
	for key, value := range output.result {
		result[key] = value
	}
	if output.resourceID != "" {
		result["resource_id"] = output.resourceID
	}
	if output.summary != "" {
		result["summary"] = output.summary
	}
	resultKey := output.resultKey
	if output.artifact != nil {
		artifact, err := writeArtifact(db, cfg, job, *output.artifact)
		if err != nil {
			return err
		}
		resultKey = artifact.StorageKey
		if output.exportResult {
			if err := store.CreateExportArtifact(db, domain.ExportArtifact{
				ID: "export-artifact-" + job.ID, JobID: job.ID, WorkspaceID: job.WorkspaceID,
				StorageKey: artifact.StorageKey, DownloadToken: "download-" + job.ID,
				ContentType: artifact.ContentType, CreatedAt: artifact.CreatedAt,
			}); err != nil {
				return fmt.Errorf("register export artifact: %w", err)
			}
		}
		result["artifacts"] = []map[string]any{{
			"id":           artifact.ID,
			"name":         artifact.Name,
			"content_type": artifact.ContentType,
			"size_bytes":   artifact.SizeBytes,
			"sha256":       artifact.Checksum,
		}}
	}
	if output.packageID != "" {
		if err := store.UpdateTemplatePackageStatus(db, output.packageID, "published", storeNow()); err != nil {
			return fmt.Errorf("update package publication: %w", err)
		}
	}
	if err := store.UpdateProcessingJobResult(db, job.ID, "completed", resultKey, result, storeNow(), ""); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("record processing result: %w", err)
		}
	}
	if output.exportResult {
		if err := store.UpdateExportJobResult(db, job.ID, "completed", resultKey, storeNow(), ""); err != nil {
			return fmt.Errorf("record export result: %w", err)
		}
	}
	return nil
}

func writeArtifact(db *sql.DB, cfg config.Config, job domain.ProcessingJob, output artifactOutput) (domain.Artifact, error) {
	if output.storageKey == "" {
		return domain.Artifact{}, errors.New("artifact storage reference is required")
	}
	target := filepath.Join(cfg.DataRoot, output.storageKey)
	if err := runtime.WriteBusinessFile(cfg, target, bytes.NewReader(output.content)); err != nil {
		return domain.Artifact{}, fmt.Errorf("write artifact: %w", err)
	}
	checksum := sha256.Sum256(output.content)
	name := output.name
	if name == "" {
		name = job.ID
	}
	artifact := domain.Artifact{
		ID:          "artifact-" + job.ID,
		JobID:       job.ID,
		WorkspaceID: job.WorkspaceID,
		Name:        name,
		Kind:        output.kind,
		StorageKey:  output.storageKey,
		ContentType: output.contentType,
		SizeBytes:   int64(len(output.content)),
		Checksum:    hex.EncodeToString(checksum[:]),
		CreatedAt:   storeNow(),
	}
	if err := store.CreateArtifact(db, artifact); err != nil {
		return domain.Artifact{}, fmt.Errorf("register artifact: %w", err)
	}
	return artifact, nil
}

func failProcessingJob(db *sql.DB, job domain.ProcessingJob, processErr error) error {
	message := "processing failed"
	if processErr == nil {
		message = ""
	}
	var firstErr error
	if err := store.UpdateProcessingJobFailure(db, job.ID, "processing_failed", message, storeNow()); err != nil && !errors.Is(err, sql.ErrNoRows) {
		firstErr = err
	}
	if isExportJobKind(job.Kind) {
		if err := store.UpdateExportJobResult(db, job.ID, "failed", "", storeNow(), message); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func isExportJobKind(kind string) bool {
	switch kind {
	case domain.JobKindExportRender, legacyDocumentExportKind, domain.JobKindExportArchive,
		legacyReportExportKind, domain.JobKindReportRender, domain.JobKindExportClone:
		return true
	default:
		return false
	}
}

func contentTypeForFormat(format string) string {
	switch strings.ToLower(format) {
	case "csv":
		return "text/csv; charset=utf-8"
	case "html":
		return "text/html; charset=utf-8"
	case "zip":
		return "application/zip"
	default:
		return "text/plain; charset=utf-8"
	}
}

func artifactExtension(name, format string) string {
	extension := filepath.Ext(name)
	if extension != "" && len(extension) <= 16 {
		return extension
	}
	if format != "" {
		return "." + strings.TrimPrefix(strings.ToLower(format), ".")
	}
	return ".txt"
}
