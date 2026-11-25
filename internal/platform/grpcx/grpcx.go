package grpcx

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"runtime/debug"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	authorizationHeader = "authorization"
	healthServicePrefix = "/grpc.health.v1.Health/"
	keepaliveTime       = 30 * time.Second
	keepaliveTimeout    = 10 * time.Second
	maxReconnectDelay   = 3 * time.Second
)

var (
	rpcRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "grpc_server_requests_total",
		Help: "Unary gRPC calls handled, by method and status code",
	}, []string{"method", "code"})
	rpcDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "grpc_server_request_duration_seconds",
		Help:    "Unary gRPC call latency",
		Buckets: prometheus.DefBuckets,
	}, []string{"method"})
)

var (
	errUnauthenticated = status.Error(codes.Unauthenticated, "service token required")
	errInternal        = status.Error(codes.Internal, "internal error")
)

func Dial(addr, token string) (*grpc.ClientConn, error) {
	return grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{Time: keepaliveTime, Timeout: keepaliveTimeout}),
		grpc.WithConnectParams(grpc.ConnectParams{
			Backoff:           backoff.Config{BaseDelay: 100 * time.Millisecond, Multiplier: 1.6, Jitter: 0.2, MaxDelay: maxReconnectDelay},
			MinConnectTimeout: 2 * time.Second,
		}),
		grpc.WithUnaryInterceptor(bearerUnary("Bearer "+token)),
	)
}

func bearerUnary(header string) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		return invoker(metadata.AppendToOutgoingContext(ctx, authorizationHeader, header), method, req, reply, cc, opts...)
	}
}

func NewServer(token string) *grpc.Server {
	return grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(loggingUnary, recoverUnary, authUnary(token)),
		grpc.KeepaliveParams(keepalive.ServerParameters{Time: keepaliveTime, Timeout: keepaliveTimeout}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{MinTime: keepaliveTime / 2, PermitWithoutStream: true}),
	)
}

func loggingUnary(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	elapsed := time.Since(start)
	code := status.Code(err).String()

	rpcRequests.WithLabelValues(info.FullMethod, code).Inc()
	rpcDuration.WithLabelValues(info.FullMethod).Observe(elapsed.Seconds())
	slog.InfoContext(ctx, "grpc", "method", info.FullMethod, "code", code, "dur_ms", elapsed.Milliseconds())

	return resp, err
}

func recoverUnary(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	defer func() {
		if p := recover(); p != nil {
			slog.ErrorContext(ctx, "grpc panic", "method", info.FullMethod, "panic", p, "stack", string(debug.Stack()))
			resp, err = nil, errInternal
		}
	}()
	return handler(ctx, req)
}

func authUnary(token string) grpc.UnaryServerInterceptor {
	want := []byte("Bearer " + token)
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if !strings.HasPrefix(info.FullMethod, healthServicePrefix) && !bearerMatches(metadata.ValueFromIncomingContext(ctx, authorizationHeader), want) {
			return nil, errUnauthenticated
		}
		return handler(ctx, req)
	}
}

func bearerMatches(vals []string, want []byte) bool {
	got := ""
	if len(vals) > 0 {
		got = vals[0]
	}
	return subtle.ConstantTimeCompare([]byte(got), want) == 1
}
