package grpcx

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func Dial(addr, token string) (*grpc.ClientConn, error) {
	return grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(func(ctx context.Context, method string, req, reply any, clientConnection *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
			if token != "" {
				ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
			}
			return invoker(ctx, method, req, reply, clientConnection, opts...)
		}),
	)
}

func NewServer(token string) *grpc.Server {
	return grpc.NewServer(grpc.ChainUnaryInterceptor(loggingUnary, authUnary(token)))
}

func loggingUnary(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)

	slog.InfoContext(ctx, "grpc", "method", info.FullMethod, "code", status.Code(err).String(), "dur_ms", time.Since(start).Milliseconds())

	return resp, err
}

func authUnary(token string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if token == "" {
			return handler(ctx, req)
		}

		md, _ := metadata.FromIncomingContext(ctx)

		got := ""

		if vals := md.Get("authorization"); len(vals) > 0 {
			got = vals[0]
		}

		if got != "Bearer"+token {
			return nil, status.Error(codes.Unauthenticated, "service token required")
		}
		return handler(ctx, req)
	}
}
