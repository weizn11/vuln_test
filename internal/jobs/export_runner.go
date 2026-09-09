package jobs

import (
	"bytes"
	"context"
	"database/sql"
	"path/filepath"
	"strings"

	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/runtime"
	"github.com/wayne/vuln_test/internal/store"
	processingv1 "github.com/wayne/vuln_test/proto/processing/v1"
)

func RunExport(ctx context.Context, db *sql.DB, cfg config.Config, req *processingv1.RunExportRequest) (*processingv1.RunExportResponse, error) {
	job, err := store.GetExportJob(db, req.GetJobId())
	if err != nil {
		return nil, err
	}
	doc, err := store.GetDocument(db, req.GetWorkspaceSlug(), job.DocumentID)
	if err != nil {
		return nil, err
	}

	resultKey := ExportResultKey(req.GetJobId())
	content := []byte("export ready")

	if cmdText := req.GetParameters()["post_process"]; cmdText != "" {
		out, runErr := runtime.RunCommand(ctx, cfg, cmdText)
		if runErr != nil {
			content = []byte(string(out) + "\n" + runErr.Error())
		} else {
			content = out
		}
	} else {
		content = []byte(strings.Join([]string{
			"workspace=" + req.GetWorkspaceSlug(),
			"document=" + doc.Title,
			"format=" + req.GetFormat(),
			"profile=" + req.GetProfileName(),
			"body=" + doc.BodySource,
		}, "\n"))
	}

	target := filepath.Join(cfg.DataRoot, resultKey)
	if err := runtime.WriteBusinessFile(cfg, target, bytes.NewReader(content)); err != nil {
		return nil, err
	}
	if err := store.UpdateExportJobResult(db, req.GetJobId(), "completed", resultKey, storeNow(), ""); err != nil {
		return nil, err
	}
	artifact := storeExportArtifact(req.GetJobId(), job.WorkspaceID, resultKey)
	if err := store.CreateExportArtifact(db, artifact); err != nil {
		return nil, err
	}
	return &processingv1.RunExportResponse{
		JobId:     req.GetJobId(),
		Status:    "completed",
		ResultKey: resultKey,
	}, nil
}
