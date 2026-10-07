package grpcapp

import (
	"context"
	"crypto/subtle"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const header = "x-service-token"

func NewAuthInterceptor(token string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok || len(md) <= 0 {
			return nil, status.Error(codes.Unauthenticated, "нет методанных")
		}
		mdHeader := md.Get(header)
		if len(mdHeader) <= 0 {
			return nil, status.Error(codes.Unauthenticated, "пустой заголовок")
		}
		compareCod := subtle.ConstantTimeCompare([]byte(token), []byte(mdHeader[0]))
		if compareCod == 0 {
			return nil, status.Error(codes.Unauthenticated, "заголовок не соответствует")
		}
		return handler(ctx, req)
	}
}