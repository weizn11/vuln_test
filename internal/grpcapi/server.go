package grpcapi

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/config"
	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
	"google.golang.org/grpc"
)

func NewGRPCServer(cfg config.Config, db *sql.DB, dispatchers ...JobDispatcher) *grpc.Server {
	server := grpc.NewServer(grpc.UnaryInterceptor(tokenUnaryInterceptor(cfg.InternalToken)))
	processingv1.RegisterExportServiceServer(server, &exportService{cfg: cfg, db: db})
	var dispatcher JobDispatcher
	if len(dispatchers) > 0 {
		dispatcher = dispatchers[0]
	}
	processingv1.RegisterJobServiceServer(server, &jobService{dispatcher: dispatcher})
	processingv1.RegisterArtifactServiceServer(server, &artifactService{cfg: cfg, db: db})
	processingv1.RegisterPreviewServiceServer(server, &previewService{cfg: cfg, db: db})
	processingv1.RegisterProbeServiceServer(server, &probeService{cfg: cfg, db: db})
	return server
}
