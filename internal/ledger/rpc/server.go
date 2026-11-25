package rpc

import (
	"context"

	"github.com/google/uuid"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/ledger/model"
	"github.com/luke-h1/ledger/internal/ledger/store"
	"github.com/luke-h1/ledger/internal/platform/pagination"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	ledgerv1.UnimplementedLedgerServiceServer
	Store *store.Gorm
}

func (s *Server) ListAssets(ctx context.Context, req *ledgerv1.ListAssetsRequest) (*ledgerv1.ListAssetsResponse, error) {
	page := max(int(req.GetPage()), 1)
	rows, total, err := s.Store.ListAssets(ctx, page, pagination.ClampLimit(req.GetLimit()))
	if err != nil {
		return nil, moneyErr(err)
	}
	out := make([]*ledgerv1.Asset, 0, len(rows))
	for _, row := range rows {
		out = append(out, toAsset(row))
	}
	return &ledgerv1.ListAssetsResponse{Assets: out, TotalCount: total}, nil
}

func (s *Server) EnsureUserAccounts(ctx context.Context, req *ledgerv1.EnsureUserAccountsRequest) (*ledgerv1.EnsureUserAccountsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	rows, err := s.Store.EnsureUserAccounts(ctx, userID)
	if err != nil {
		return nil, moneyErr(err)
	}
	out := make([]*ledgerv1.LedgerAccount, 0, len(rows))
	for _, row := range rows {
		item := &ledgerv1.LedgerAccount{Id: row.ID.String(), AssetId: row.AssetID, Kind: row.Kind}
		if row.UserID != nil {
			item.UserId = row.UserID.String()
		}
		out = append(out, item)
	}
	return &ledgerv1.EnsureUserAccountsResponse{Accounts: out}, nil
}

func (s *Server) ListTransfers(ctx context.Context, req *ledgerv1.ListTransfersRequest) (*ledgerv1.ListTransfersResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	rows, next, hasMore, err := s.Store.ListTransfers(ctx, userID, req.GetCursor(), pagination.ClampLimit(req.GetLimit()))
	if err != nil {
		return nil, moneyErr(err)
	}
	out := make([]*ledgerv1.Transfer, 0, len(rows))
	for _, row := range rows {
		out = append(out, toTransfer(row))
	}
	return &ledgerv1.ListTransfersResponse{Transfers: out, NextCursor: next, HasMore: hasMore}, nil
}

func toAsset(row model.Asset) *ledgerv1.Asset {
	asset := &ledgerv1.Asset{
		Id:            row.ID,
		Symbol:        row.Symbol,
		Name:          row.Name,
		Decimals:      row.Decimals,
		Model:         row.Model,
		Confirmations: row.Confirmations,
		MintedTotal:   row.MintedTotal.String(),
	}
	if row.SupplyCap.Valid {
		asset.SupplyCap = row.SupplyCap.Decimal.String()
	}
	return asset
}
