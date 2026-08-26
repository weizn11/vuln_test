package lib

import (
	"context"
	"time"

	processingv1 "github.com/wayne/vuln_test/proto/processing/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type GRPCClient struct {
	conn     *grpc.ClientConn
	Artifact processingv1.ArtifactServiceClient
}

func NewGRPCClient(target TargetConfig) (*GRPCClient, error) {
	conn, err := grpc.NewClient(target.GRPCAddr(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &GRPCClient{
		conn:     conn,
		Artifact: processingv1.NewArtifactServiceClient(conn),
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
	return metadata.NewOutgoingContext(ctx, metadata.Pairs("x-internal-token", token)), cancel
}
