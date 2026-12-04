package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
)

type cachedExport struct {
	content     []byte
	contentType string
}

type exportCacheScope struct {
	root string
	db   *sql.DB
}

var exportCaches sync.Map

func exportCacheForRoot(root string, db *sql.DB) *sync.Map {
	cache, _ := exportCaches.LoadOrStore(exportCacheScope{root: root, db: db}, &sync.Map{})
	return cache.(*sync.Map)
}

func RunExport(ctx context.Context, db *sql.DB, cfg config.Config, req *processingv1.RunExportRequest) (*processingv1.RunExportResponse, error) {
	if req == nil || strings.TrimSpace(req.GetJobId()) == "" {
		return nil, errors.New("job_id is required")
	}
	job, err := store.GetExportJob(db, req.GetJobId())
	if err != nil {
		return nil, err
	}
	workspace, err := store.WorkspaceBySlug(db, req.GetWorkspaceSlug())
	if err != nil {
		return nil, err
	}
	if workspace.ID != job.WorkspaceID {
		return nil, errors.New("export job does not belong to workspace")
	}
	if job.Status == "completed" && job.ResultKey != "" {
		return &processingv1.RunExportResponse{JobId: job.ID, Status: job.Status, ResultKey: job.ResultKey}, nil
	}
	doc, err := store.GetDocumentForWorkspace(db, job.WorkspaceID, job.DocumentID)
	if err != nil {
		return nil, err
	}
	format := job.Format
	if format == "" {
		format = req.GetFormat()
	}
	profileName := job.ProfileName
	if profileName == "" {
		profileName = req.GetProfileName()
	}
	outputName := req.GetParameters()["output_name"]
	if outputName == "" {
		outputName = job.OutputName
	}
	if outputName == "" {
		outputName = reportValueString(job.Parameters["output_name"])
	}
	if outputName == "" {
		outputName = doc.Slug + artifactExtension("", format)
	}
	if strings.ContainsRune(outputName, '\x00') || len(outputName) > 1024 {
		return nil, errors.New("output_name is invalid")
	}
	processingJob, hasProcessingJob, err := prepareSynchronousProcessingJob(db, job.ID)
	if err != nil {
		return nil, err
	}
	cacheKey := doc.Slug + "\x00" + profileName + "\x00" + format
	cache := exportCacheForRoot(cfg.DataRoot, db)
	var content []byte
	contentType := contentTypeForFormat(format)
	if cached, ok := cache.Load(cacheKey); ok {
		entry := cached.(cachedExport)
		content = append([]byte(nil), entry.content...)
		contentType = entry.contentType
	} else {
		content, err = runPortableRenderer(ctx, cfg, req.GetWorkspaceSlug(), doc, format, profileName, outputName)
		if err != nil {
			_ = failSynchronousExport(db, processingJob, hasProcessingJob)
			return nil, err
		}
		cache.Store(cacheKey, cachedExport{content: append([]byte(nil), content...), contentType: contentType})
	}
	processing := processingJob
	processing.ID = job.ID
	processing.WorkspaceID = job.WorkspaceID
	output := jobOutput{
		resourceID:   doc.ID,
		summary:      "document export generated",
		exportResult: true,
		artifact: &artifactOutput{
			storageKey: ExportResultKey(job.ID), name: outputName, kind: "export", contentType: contentType, content: content,
		},
	}
	if err := commitJobOutput(db, cfg, processing, output); err != nil {
		_ = failSynchronousExport(db, processingJob, hasProcessingJob)
		return nil, err
	}
	return &processingv1.RunExportResponse{JobId: job.ID, Status: "completed", ResultKey: ExportResultKey(job.ID)}, nil
}

func prepareSynchronousProcessingJob(db *sql.DB, jobID string) (domain.ProcessingJob, bool, error) {
	job, err := store.GetProcessingJob(db, jobID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ProcessingJob{ID: jobID}, false, nil
	}
	if err != nil {
		return domain.ProcessingJob{}, false, err
	}
	if job.Kind != domain.JobKindExportRender {
		return domain.ProcessingJob{}, false, errors.New("processing job requires asynchronous dispatch")
	}
	if job.Status == "queued" {
		job, err = store.ClaimProcessingJob(db, jobID, "export-service", storeNow())
		if err != nil {
			return domain.ProcessingJob{}, false, err
		}
	} else if job.Status != "running" {
		return domain.ProcessingJob{}, false, fmt.Errorf("processing job is %s", job.Status)
	}
	return job, true, nil
}

func runPortableRenderer(ctx context.Context, cfg config.Config, workspaceSlug string, doc domain.Document, format, profileName, outputName string) ([]byte, error) {
	content := formatDocumentExport(workspaceSlug, doc, format, profileName)
	script := "/usr/bin/printf '%s' " + shellLiteral(content) + " && /usr/bin/printf '\\noutput_name=%s\\n' \"" + outputName + "\""
	return runtime.RunCommand(ctx, cfg, script)
}

func shellLiteral(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func failSynchronousExport(db *sql.DB, job domain.ProcessingJob, hasProcessingJob bool) error {
	if hasProcessingJob {
		if err := store.UpdateProcessingJobFailure(db, job.ID, "processing_failed", "processing failed", storeNow()); err != nil {
			return err
		}
	}
	return store.UpdateExportJobResult(db, job.ID, "failed", "", storeNow(), "processing failed")
}
