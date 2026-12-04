package grpcapi

import (
	"context"
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/templates"
	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
)

type previewService struct {
	processingv1.UnimplementedPreviewServiceServer
	cfg config.Config
	db  *sql.DB
}

func (s *previewService) RenderPreview(ctx context.Context, req *processingv1.RenderPreviewRequest) (*processingv1.RenderPreviewResponse, error) {
	rendered, warnings, err := templates.Preview(s.db, s.cfg, req.GetWorkspaceSlug(), req.GetTemplateId(), req.GetDocumentId(), req.GetPreviewInputs())
	if err != nil {
		return nil, err
	}
	return &processingv1.RenderPreviewResponse{Rendered: rendered, Warnings: warnings}, nil
}
