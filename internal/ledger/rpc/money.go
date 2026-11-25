package rpc

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/ledger/model"
	"github.com/luke-h1/ledger/internal/ledger/store"
	"github.com/luke-h1/ledger/internal/platform/db"
	"github.com/luke-h1/ledger/internal/platform/idempotency"
	"github.com/luke-h1/ledger/internal/platform/pagination"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) Mint(ctx context.Context, req *ledgerv1.MintRequest) (*ledgerv1.MintResponse, error) {
	userID, amount, err := userAmount(req.GetUserId(), req.GetAmount())
	if err != nil {
		return nil, err
	}
	if req.GetIdempotencyKey() == "" || req.GetAssetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "asset and idempotency key are required")
	}
	row, replayed, err := s.Store.Mint(ctx, userID, req.GetAssetId(), amount, req.GetIdempotencyKey(), req.GetRequestHash())
	if err != nil {
		return nil, moneyErr(err)
	}
	return &ledgerv1.MintResponse{Transfer: toTransfer(row), Replayed: replayed}, nil
}

func (s *Server) Transfer(ctx context.Context, req *ledgerv1.TransferRequest) (*ledgerv1.TransferResponse, error) {
	fromID, amount, err := userAmount(req.GetFromUserId(), req.GetAmount())
	if err != nil {
		return nil, err
	}
	toID, err := uuid.Parse(req.GetToUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	if req.GetIdempotencyKey() == "" || req.GetAssetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "asset and idempotency key are required")
	}
	row, replayed, err := s.Store.Transfer(ctx, fromID, toID, req.GetAssetId(), amount, req.GetIdempotencyKey(), req.GetRequestHash())
	if err != nil {
		return nil, moneyErr(err)
	}
	return &ledgerv1.TransferResponse{Transfer: toTransfer(row), Replayed: replayed}, nil
}

func (s *Server) ApplyDeposit(ctx context.Context, req *ledgerv1.ApplyDepositRequest) (*ledgerv1.ApplyDepositResponse, error) {
	ref, err := depositRef(req.GetUserId(), req.GetAssetId(), req.GetAmount(), req.GetTxId(), req.GetOutputIndex())
	if err != nil {
		return nil, err
	}
	row, replayed, err := s.Store.Deposit(ctx, ref)
	if err != nil {
		return nil, moneyErr(err)
	}
	return &ledgerv1.ApplyDepositResponse{Transfer: toTransfer(row), Replayed: replayed}, nil
}

func (s *Server) ReverseDeposit(ctx context.Context, req *ledgerv1.ReverseDepositRequest) (*ledgerv1.ReverseDepositResponse, error) {
	ref, err := depositRef(req.GetUserId(), req.GetAssetId(), req.GetAmount(), req.GetTxId(), req.GetOutputIndex())
	if err != nil {
		return nil, err
	}
	row, replayed, err := s.Store.ReverseDeposit(ctx, ref)
	if err != nil {
		return nil, moneyErr(err)
	}
	return &ledgerv1.ReverseDepositResponse{Transfer: toTransfer(row), Replayed: replayed}, nil
}

func depositRef(user, asset, amount, txID string, outputIndex int32) (store.DepositRef, error) {
	userID, amt, err := userAmount(user, amount)
	if err != nil {
		return store.DepositRef{}, err
	}
	if asset == "" || txID == "" {
		return store.DepositRef{}, status.Error(codes.InvalidArgument, "asset and tx id are required")
	}
	return store.DepositRef{UserID: userID, AssetID: asset, TxID: txID, OutputIndex: outputIndex, Amount: amt}, nil
}

func (s *Server) GetBalance(ctx context.Context, req *ledgerv1.GetBalanceRequest) (*ledgerv1.GetBalanceResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	bal, fromReplica, err := s.Store.Balance(ctx, userID, req.GetAssetId(), req.GetMinSequence())
	if err != nil {
		return nil, moneyErr(err)
	}
	return &ledgerv1.GetBalanceResponse{Balance: toBalance(bal, userID), FromReplica: fromReplica}, nil
}

func (s *Server) BatchGetBalances(ctx context.Context, req *ledgerv1.BatchGetBalancesRequest) (*ledgerv1.BatchGetBalancesResponse, error) {
	queries := req.GetQueries()
	users := make([]uuid.UUID, len(queries))
	var minSequence int64
	for i, query := range queries {
		userID, err := uuid.Parse(query.GetUserId())
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "user id")
		}
		users[i] = userID
		minSequence = max(minSequence, query.GetMinSequence())
	}
	rows, err := s.Store.UserBalances(ctx, users, minSequence)
	if err != nil {
		return nil, moneyErr(err)
	}
	return &ledgerv1.BatchGetBalancesResponse{Balances: batchBalances(queries, users, rows)}, nil
}

func batchBalances(queries []*ledgerv1.GetBalanceRequest, users []uuid.UUID, rows []store.UserBalance) []*ledgerv1.Balance {
	byUser := make(map[uuid.UUID][]model.Balance, len(users))
	for _, row := range rows {
		byUser[row.UserID] = append(byUser[row.UserID], row.Balance)
	}
	out := make([]*ledgerv1.Balance, 0, len(rows))
	listed := map[uuid.UUID]struct{}{}
	for i, query := range queries {
		userID := users[i]
		assetID := query.GetAssetId()
		if assetID == "" {
			if _, ok := listed[userID]; ok {
				continue
			}
			listed[userID] = struct{}{}
			for _, bal := range byUser[userID] {
				out = append(out, toBalance(bal, userID))
			}
			continue
		}
		for _, bal := range byUser[userID] {
			if bal.AssetID == assetID {
				out = append(out, toBalance(bal, userID))
				break
			}
		}
	}
	return out
}

func (s *Server) ListEntries(ctx context.Context, req *ledgerv1.ListEntriesRequest) (*ledgerv1.ListEntriesResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	limit := pagination.ClampLimit(req.GetLimit())
	rows, next, hasMore, err := s.Store.ListEntries(ctx, userID, req.GetAssetId(), req.GetCursor(), limit, req.GetMinSequence())
	if err != nil {
		return nil, moneyErr(err)
	}
	out := make([]*ledgerv1.JournalEntry, 0, len(rows))
	for _, row := range rows {
		item := &ledgerv1.JournalEntry{
			Id: row.ID.String(), Sequence: row.Sequence, TransferId: row.TransferID.String(),
			AccountId: row.AccountID.String(), AssetId: row.AssetID, Amount: row.Amount.String(),
			CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339Nano),
		}
		if row.CounterpartyUserID != nil {
			item.CounterpartyUserId = row.CounterpartyUserID.String()
		}
		out = append(out, item)
	}
	return &ledgerv1.ListEntriesResponse{Entries: out, NextCursor: next, HasMore: hasMore}, nil
}

func (s *Server) RegisterAsset(ctx context.Context, req *ledgerv1.RegisterAssetRequest) (*ledgerv1.RegisterAssetResponse, error) {
	if req.GetId() == "" || req.GetSymbol() == "" {
		return nil, status.Error(codes.InvalidArgument, "id and symbol are required")
	}
	asset := model.Asset{
		ID: req.GetId(), Symbol: req.GetSymbol(), Name: req.GetName(), Decimals: req.GetDecimals(),
		Model: req.GetModel(), Confirmations: req.GetConfirmations(),
	}
	if req.GetSupplyCap() != "" {
		supplyCap, err := decimal.NewFromString(req.GetSupplyCap())
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "supply cap")
		}
		asset.SupplyCap = decimal.NullDecimal{Decimal: supplyCap, Valid: true}
	}
	saved, err := s.Store.RegisterAsset(ctx, asset)
	if err != nil {
		return nil, moneyErr(err)
	}
	return &ledgerv1.RegisterAssetResponse{Asset: toAsset(saved)}, nil
}

func (s *Server) CheckInvariants(ctx context.Context, _ *ledgerv1.CheckInvariantsRequest) (*ledgerv1.CheckInvariantsResponse, error) {
	rows, err := s.Store.CheckInvariants(ctx)
	if err != nil {
		return nil, moneyErr(err)
	}
	out := make([]*ledgerv1.InvariantViolation, 0, len(rows))
	for _, row := range rows {
		out = append(out, &ledgerv1.InvariantViolation{Code: row.Code, Detail: row.Detail})
	}
	return &ledgerv1.CheckInvariantsResponse{Ok: len(out) == 0, Violations: out}, nil
}

func (s *Server) RebuildBalances(ctx context.Context, _ *ledgerv1.RebuildBalancesRequest) (*ledgerv1.RebuildBalancesResponse, error) {
	n, matched, err := s.Store.RebuildBalances(ctx)
	if err != nil {
		return nil, moneyErr(err)
	}
	return &ledgerv1.RebuildBalancesResponse{Accounts: n, Matched: matched}, nil
}

func (s *Server) CreateHold(ctx context.Context, req *ledgerv1.CreateHoldRequest) (*ledgerv1.CreateHoldResponse, error) {
	userID, amount, err := userAmount(req.GetUserId(), req.GetAmount())
	if err != nil {
		return nil, err
	}
	if req.GetIdempotencyKey() == "" || req.GetAssetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "asset and idempotency key are required")
	}
	row, replayed, err := s.Store.CreateHold(ctx, userID, req.GetAssetId(), amount, req.GetIdempotencyKey(), req.GetRequestHash())
	if err != nil {
		return nil, moneyErr(err)
	}
	return &ledgerv1.CreateHoldResponse{Hold: toHold(row), Replayed: replayed}, nil
}

func (s *Server) ReleaseHold(ctx context.Context, req *ledgerv1.ReleaseHoldRequest) (*ledgerv1.ReleaseHoldResponse, error) {
	id, err := uuid.Parse(req.GetHoldId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "hold id")
	}
	row, err := s.Store.ReleaseHold(ctx, id)
	if err != nil {
		return nil, moneyErr(err)
	}
	return &ledgerv1.ReleaseHoldResponse{Hold: toHold(row)}, nil
}

func (s *Server) SettleHold(ctx context.Context, req *ledgerv1.SettleHoldRequest) (*ledgerv1.SettleHoldResponse, error) {
	id, err := uuid.Parse(req.GetHoldId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "hold id")
	}
	row, err := s.Store.SettleHold(ctx, id)
	if err != nil {
		return nil, moneyErr(err)
	}
	return &ledgerv1.SettleHoldResponse{Hold: toHold(row)}, nil
}

func userAmount(user, amount string) (uuid.UUID, decimal.Decimal, error) {
	id, err := uuid.Parse(user)
	if err != nil {
		return uuid.Nil, decimal.Zero, status.Error(codes.InvalidArgument, "user id")
	}
	amt, err := decimal.NewFromString(amount)
	if err != nil || !amt.IsPositive() {
		return uuid.Nil, decimal.Zero, status.Error(codes.InvalidArgument, "amount")
	}
	return id, amt, nil
}

func moneyErr(err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return status.Error(codes.NotFound, "not found")
	case errors.Is(err, store.ErrBadAmount):
		return status.Error(codes.InvalidArgument, store.ErrBadAmount.Error())
	case errors.Is(err, store.ErrInsufficient):
		return status.Error(codes.FailedPrecondition, store.ErrInsufficient.Error())
	case errors.Is(err, store.ErrSupplyCap), errors.Is(err, store.ErrSameAccount), errors.Is(err, store.ErrHoldClosed):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, idempotency.ErrHashMismatch):
		return status.Error(codes.AlreadyExists, idempotency.ErrHashMismatch.Error())
	case db.IsUniqueViolation(err):
		return status.Error(codes.AlreadyExists, "already exists")
	case errors.Is(err, pagination.ErrBadCursor):
		return status.Error(codes.InvalidArgument, "invalid cursor")
	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func toTransfer(row model.Transfer) *ledgerv1.Transfer {
	item := &ledgerv1.Transfer{
		Id: row.ID.String(), AssetId: row.AssetID, Amount: row.Amount.String(), Kind: row.Kind,
		Sequence: row.Sequence, CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339Nano),
		FromAccountId: row.FromAccount.String(), ToAccountId: row.ToAccount.String(),
	}
	if row.UserID != nil {
		item.UserId = row.UserID.String()
	}
	if row.IdempotencyKey != nil {
		item.IdempotencyKey = *row.IdempotencyKey
	}
	return item
}

func toBalance(row model.Balance, userID uuid.UUID) *ledgerv1.Balance {
	return &ledgerv1.Balance{
		AccountId: row.AccountID.String(), AssetId: row.AssetID, Amount: row.Amount.String(),
		Sequence: row.Sequence, UserId: userID.String(),
	}
}

func toHold(row model.Hold) *ledgerv1.Hold {
	item := &ledgerv1.Hold{
		Id: row.ID.String(), UserId: row.UserID.String(), AssetId: row.AssetID,
		Amount: row.Amount.String(), Status: row.Status,
	}
	if row.TransferID != nil {
		item.TransferId = row.TransferID.String()
	}
	return item
}
