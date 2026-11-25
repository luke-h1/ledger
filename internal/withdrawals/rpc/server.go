package rpc

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/platform/idempotency"
	"github.com/luke-h1/ledger/internal/platform/pagination"
	"github.com/luke-h1/ledger/internal/withdrawals/wd"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	ledgerv1.UnimplementedWithdrawalServiceServer
	Svc *wd.Service
}

func (s *Server) CreateWithdrawal(ctx context.Context, req *ledgerv1.CreateWithdrawalRequest) (*ledgerv1.CreateWithdrawalResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	amount, err := decimal.NewFromString(req.GetAmount())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "amount")
	}
	row, replayed, err := s.Svc.Create(ctx, userID, req.GetAssetId(), req.GetDestAddress(), req.GetIdempotencyKey(), req.GetRequestHash(), amount, req.GetStepUpOk())
	if err != nil {
		return nil, statusOf(err)
	}
	return &ledgerv1.CreateWithdrawalResponse{Withdrawal: toProto(row), Replayed: replayed}, nil
}

func (s *Server) GetWithdrawal(ctx context.Context, req *ledgerv1.GetWithdrawalRequest) (*ledgerv1.GetWithdrawalResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "id")
	}
	row, err := s.Svc.Get(ctx, userID, id)
	if errors.Is(err, wd.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "withdrawal not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	return &ledgerv1.GetWithdrawalResponse{Withdrawal: toProto(row)}, nil
}

func (s *Server) ListWithdrawals(ctx context.Context, req *ledgerv1.ListWithdrawalsRequest) (*ledgerv1.ListWithdrawalsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	limit := pagination.ClampLimit(req.GetLimit())
	rows, err := s.Svc.List(ctx, userID, limit)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	out := make([]*ledgerv1.Withdrawal, 0, len(rows))
	for _, row := range rows {
		out = append(out, toProto(row))
	}
	return &ledgerv1.ListWithdrawalsResponse{Withdrawals: out, TotalCount: int64(len(out))}, nil
}

func toProto(row wd.Withdrawal) *ledgerv1.Withdrawal {
	item := &ledgerv1.Withdrawal{
		Id: row.ID.String(), UserId: row.UserID.String(), AssetId: row.AssetID, Amount: row.Amount.String(),
		DestAddress: row.DestAddress, Status: row.Status, Fee: row.Fee.String(),
		CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339Nano), UpdatedAt: row.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
	if row.TxID != nil {
		item.TxId = *row.TxID
	}
	return item
}

func statusOf(err error) error {
	var upstream interface{ GRPCStatus() *status.Status }
	switch {
	case errors.Is(err, wd.ErrStepUp):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, idempotency.ErrHashMismatch), errors.Is(err, wd.ErrInProgress):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, wd.ErrBadRequest):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.As(err, &upstream):
		return upstream.GRPCStatus().Err()
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
