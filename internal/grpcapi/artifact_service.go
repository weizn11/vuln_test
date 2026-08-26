package grpcapi

import (
	"context"
	"database/sql"

	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/jobs"
	processingv1 "github.com/wayne/vuln_test/proto/processing/v1"
)

type artifactService struct {
	processingv1.UnimplementedArtifactServiceServer
	cfg config.Config
	db  *sql.DB
}

func (s *artifactService) ReadArtifact(ctx context.Context, req *processingv1.ReadArtifactRequest) (*processingv1.ReadArtifactResponse, error) {
	content, err := jobs.ReadArtifact(s.cfg, req.GetArtifactKey())
	if err != nil {
		return nil, err
	}
	return &processingv1.ReadArtifactResponse{
		ArtifactKey: req.GetArtifactKey(),
		Content:     content,
		ContentType: "text/plain; charset=utf-8",
	}, nil
}
