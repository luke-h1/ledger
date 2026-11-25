package rpc

import (
	"context"
	"errors"

	"github.com/google/uuid"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/chainwatcher/watch"
	"github.com/luke-h1/ledger/internal/platform/pagination"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	ledgerv1.UnimplementedChainWatcherServiceServer
	Loop *watch.Loop
}

func (s *Server) GetDeposit(ctx context.Context, req *ledgerv1.GetDepositRequest) (*ledgerv1.GetDepositResponse, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "id")
	}
	row, err := s.Loop.Get(ctx, id)
	if errors.Is(err, watch.ErrNotFound) {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	return &ledgerv1.GetDepositResponse{Deposit: toDeposit(row)}, nil
}

func (s *Server) ListDeposits(ctx context.Context, req *ledgerv1.ListDepositsRequest) (*ledgerv1.ListDepositsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	limit := pagination.ClampLimit(req.GetLimit())
	rows, next, more, err := s.Loop.List(ctx, userID, req.GetCursor(), limit)
	if errors.Is(err, pagination.ErrBadCursor) {
		return nil, status.Error(codes.InvalidArgument, "invalid cursor")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	out := make([]*ledgerv1.Deposit, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDeposit(row))
	}
	return &ledgerv1.ListDepositsResponse{Deposits: out, NextCursor: next, HasMore: more}, nil
}

func toDeposit(row watch.Deposit) *ledgerv1.Deposit {
	item := &ledgerv1.Deposit{
		Id: row.ID.String(), UserId: row.UserID.String(), AssetId: row.AssetID, TxId: row.TxID,
		OutputIndex: row.OutputIndex, Address: row.Address, Amount: row.Amount.String(),
		Status: row.Status, Confirmations: row.Confirmations,
	}
	if row.LedgerSequence != nil {
		item.LedgerSequence = *row.LedgerSequence
	}
	return item
}
