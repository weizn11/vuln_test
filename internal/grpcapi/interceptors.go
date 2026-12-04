package grpcapi

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func tokenUnaryInterceptor(expected string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, _ := metadata.FromIncomingContext(ctx)
		values := md.Get("x-internal-token")
		if len(values) == 0 || values[0] != expected {
			return nil, status.Error(codes.Unauthenticated, "invalid internal token")
		}
		requestIDs := md.Get("x-request-id")
		if len(requestIDs) == 0 || requestIDs[0] == "" {
			return nil, status.Error(codes.InvalidArgument, "request id is required")
		}
		return handler(ctx, req)
	}
}
