package grpcapi

import (
	"context"

	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// JobDispatcher 接收已经持久化的业务任务，避免在 RPC 边界复制任务内容。
type JobDispatcher interface {
	DispatchJob(ctx context.Context, jobID, workspaceSlug string) error
}

type jobService struct {
	processingv1.UnimplementedJobServiceServer
	dispatcher JobDispatcher
}

func (s *jobService) Dispatch(ctx context.Context, req *processingv1.DispatchJobRequest) (*processingv1.DispatchJobResponse, error) {
	if s.dispatcher == nil {
		return nil, status.Error(codes.Unavailable, "job dispatcher unavailable")
	}
	if err := s.dispatcher.DispatchJob(ctx, req.GetJobId(), req.GetWorkspaceSlug()); err != nil {
		return nil, err
	}
	return &processingv1.DispatchJobResponse{JobId: req.GetJobId(), Status: "queued"}, nil
}
