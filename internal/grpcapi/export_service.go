package grpcapi

import (
	"context"
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/jobs"
	"github.com/weizn11/atlas-local-docs/internal/store"
	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
)

type exportService struct {
	processingv1.UnimplementedExportServiceServer
	cfg config.Config
	db  *sql.DB
}

func (s *exportService) RunExport(ctx context.Context, req *processingv1.RunExportRequest) (*processingv1.RunExportResponse, error) {
	return jobs.RunExport(ctx, s.db, s.cfg, req)
}

func (s *exportService) GetExportStatus(ctx context.Context, req *processingv1.GetExportStatusRequest) (*processingv1.GetExportStatusResponse, error) {
	job, err := store.GetExportJob(s.db, req.GetJobId())
	if err != nil {
		return nil, err
	}
	return &processingv1.GetExportStatusResponse{
		JobId:        job.ID,
		Status:       job.Status,
		ResultKey:    job.ResultKey,
		ErrorMessage: job.Error,
	}, nil
}
