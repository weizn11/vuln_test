package grpcapi

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/config"
	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type Client struct {
	cfg      config.Config
	conn     *grpc.ClientConn
	Export   processingv1.ExportServiceClient
	Jobs     processingv1.JobServiceClient
	Artifact processingv1.ArtifactServiceClient
	Preview  processingv1.PreviewServiceClient
	Probe    processingv1.ProbeServiceClient
}

func NewClient(cfg config.Config) (*Client, error) {
	addr := fmt.Sprintf("%s:%d", cfg.BindHost, cfg.GRPCPort)
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{
		cfg:      cfg,
		conn:     conn,
		Export:   processingv1.NewExportServiceClient(conn),
		Jobs:     processingv1.NewJobServiceClient(conn),
		Artifact: processingv1.NewArtifactServiceClient(conn),
		Preview:  processingv1.NewPreviewServiceClient(conn),
		Probe:    processingv1.NewProbeServiceClient(conn),
	}, nil
}

func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *Client) InternalContext(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-internal-token", c.cfg.InternalToken, "x-request-id", uuid.NewString()))
	return ctx, cancel
}
