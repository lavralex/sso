// Package grpcapp adapts gRPC requests to the service layer and enforces service-to-service authentication.
package grpcapp

import (
	"context"
	"crypto/subtle"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const header = "x-service-token"

// NewAuthInterceptor returns a unary interceptor that rejects requests missing a valid service token.
func NewAuthInterceptor(token string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok || len(md) <= 0 {
			return nil, status.Error(
				codes.Unauthenticated,
				fmt.Sprintf("%s: no metadata", info.FullMethod),
			)
		}
		mdHeader := md.Get(header)
		if len(mdHeader) <= 0 {
			return nil, status.Error(
				codes.Unauthenticated,
				fmt.Sprintf("%s: empty header", info.FullMethod),
			)
		}
		compareCod := subtle.ConstantTimeCompare([]byte(token), []byte(mdHeader[0]))
		if compareCod == 0 {
			return nil, status.Error(
				codes.Unauthenticated,
				fmt.Sprintf("%s: service token mismatch", info.FullMethod),
			)
		}
		return handler(ctx, req)
	}
}
