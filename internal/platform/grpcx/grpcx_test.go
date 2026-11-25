package grpcx

import (
	"context"
	"net"
	"testing"

	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

type prices struct {
	ledgerv1.UnimplementedPriceServiceServer
}

func (prices) ListPrices(context.Context, *ledgerv1.ListPricesRequest) (*ledgerv1.ListPricesResponse, error) {
	return &ledgerv1.ListPricesResponse{}, nil
}

func (prices) GetPrice(context.Context, *ledgerv1.GetPriceRequest) (*ledgerv1.GetPriceResponse, error) {
	panic("boom")
}

func serve(t *testing.T) string {
	t.Helper()
	srv := NewServer("secret")
	ledgerv1.RegisterPriceServiceServer(srv, prices{})
	healthpb.RegisterHealthServer(srv, health.NewServer())
	var lc net.ListenConfig
	lis, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return lis.Addr().String()
}

func client(t *testing.T, addr, token string) ledgerv1.PriceServiceClient {
	t.Helper()
	conn, err := Dial(addr, token)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return ledgerv1.NewPriceServiceClient(conn)
}

func TestDialSendsTheTokenTheServerExpects(t *testing.T) {
	_, err := client(t, serve(t), "secret").ListPrices(t.Context(), &ledgerv1.ListPricesRequest{})
	require.NoError(t, err)
}

func TestServerRejectsMissingOrWrongToken(t *testing.T) {
	addr := serve(t)
	for _, token := range []string{"", "wrong"} {
		_, err := client(t, addr, token).ListPrices(t.Context(), &ledgerv1.ListPricesRequest{})
		require.Equal(t, codes.Unauthenticated, status.Code(err), token)
		require.Equal(t, "service token required", status.Convert(err).Message())
	}
}

func TestServerTurnsPanicIntoInternalAndKeepsServing(t *testing.T) {
	c := client(t, serve(t), "secret")
	_, err := c.GetPrice(t.Context(), &ledgerv1.GetPriceRequest{})
	require.Equal(t, codes.Internal, status.Code(err))
	require.Equal(t, "internal error", status.Convert(err).Message())
	_, err = c.ListPrices(t.Context(), &ledgerv1.ListPricesRequest{})
	require.NoError(t, err)
}

func TestHealthCheckNeedsNoToken(t *testing.T) {
	conn, err := grpc.NewClient(serve(t), grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	res, err := healthpb.NewHealthClient(conn).Check(t.Context(), &healthpb.HealthCheckRequest{})
	require.NoError(t, err)
	require.Equal(t, healthpb.HealthCheckResponse_SERVING, res.GetStatus())
}
