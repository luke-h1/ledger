package rpc

import (
	"context"
	"slices"
	"time"

	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	ledgerv1.UnimplementedPriceServiceServer
	quotes []*ledgerv1.Price
}

func New() *Server {
	asOf := time.Now().UTC().Format(time.RFC3339)
	return &Server{quotes: []*ledgerv1.Price{
		{AssetId: "FAKEBTC", Quote: "USD", Price: "64000.00", AsOf: asOf},
		{AssetId: "FAKEETH", Quote: "USD", Price: "3200.00", AsOf: asOf},
		{AssetId: "FAKEUSD", Quote: "USD", Price: "1.00", AsOf: asOf},
	}}
}

func (s *Server) ListPrices(context.Context, *ledgerv1.ListPricesRequest) (*ledgerv1.ListPricesResponse, error) {
	return &ledgerv1.ListPricesResponse{Prices: s.quotes}, nil
}

func (s *Server) GetPrice(_ context.Context, req *ledgerv1.GetPriceRequest) (*ledgerv1.GetPriceResponse, error) {
	i := slices.IndexFunc(s.quotes, func(row *ledgerv1.Price) bool { return row.GetAssetId() == req.GetAssetId() })
	if i < 0 {
		return nil, status.Error(codes.NotFound, "price not found")
	}
	return &ledgerv1.GetPriceResponse{Price: s.quotes[i]}, nil
}
