package lib

import (
	"context"
	"time"

	"github.com/google/uuid"
	processingv1 "github.com/wayne/vuln_test/proto/processing/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type GRPCClient struct {
	conn     *grpc.ClientConn
	Artifact processingv1.ArtifactServiceClient
	Export   processingv1.ExportServiceClient
	Preview  processingv1.PreviewServiceClient
	Probe    processingv1.ProbeServiceClient
	Jobs     processingv1.JobServiceClient
}

func NewGRPCClient(target TargetConfig) (*GRPCClient, error) {
	conn, err := grpc.NewClient(target.GRPCAddr(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &GRPCClient{
		conn:     conn,
		Artifact: processingv1.NewArtifactServiceClient(conn),
		Export:   processingv1.NewExportServiceClient(conn),
		Preview:  processingv1.NewPreviewServiceClient(conn),
		Probe:    processingv1.NewProbeServiceClient(conn),
		Jobs:     processingv1.NewJobServiceClient(conn),
	}, nil
}

func (c *GRPCClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func InternalContext(parent context.Context, token string) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	return metadata.NewOutgoingContext(ctx, metadata.Pairs(
		"x-internal-token", token,
		"x-request-id", uuid.NewString(),
	)), cancel
}
