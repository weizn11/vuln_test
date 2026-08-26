package grpcapi

import (
	"context"
	"database/sql"

	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/integrations"
	processingv1 "github.com/wayne/vuln_test/proto/processing/v1"
)

type probeService struct {
	processingv1.UnimplementedProbeServiceServer
	cfg config.Config
	db  *sql.DB
}

func (s *probeService) RunProbe(ctx context.Context, req *processingv1.RunProbeRequest) (*processingv1.RunProbeResponse, error) {
	probe, err := integrations.RunProbe(s.db, s.cfg, req.GetWorkspaceSlug(), "", req.GetTargetUrl(), req.GetProbeMode())
	if err != nil {
		return nil, err
	}
	return &processingv1.RunProbeResponse{
		ProbeId:       probe.ID,
		Status:        probe.Status,
		ResultSummary: probe.ResultSummary,
		EvidenceKey:   probe.EvidenceKey,
	}, nil
}
