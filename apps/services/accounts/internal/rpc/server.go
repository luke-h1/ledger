package rpc

import (
	"context"
	"errors"

	"github.com/google/uuid"
	ledgerv1 "github.com/luke-h1/ledger/apps/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/apps/services/accounts/internal/model"
	"github.com/luke-h1/ledger/apps/services/accounts/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	ledgerv1.UnimplementedAccountsServiceServer
	Store *store.Gorm
}

func (s *Server) EnsureProfile(ctx context.Context, req *ledgerv1.EnsureProfileRequest) (*ledgerv1.EnsureProfileResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())

	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}

	profile, wallets, err := s.Store.EnsureProfile(ctx, userID, req.GetEmail(), req.GetDisplayName(), req.GetScope(), req.GetAssetIds())

	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}

	_ = wallets

	return &ledgerv1.EnsureProfileResponse{Profile: toProfile(profile)}, nil
}

func (s *Server) GetProfile(ctx context.Context, req *ledgerv1.GetProfileRequest) (*ledgerv1.GetProfileResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())

	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}

	profile, err := s.Store.Profile(ctx, userID)

	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "profile not found")
	}

	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &ledgerv1.GetProfileResponse{Profile: toProfile(profile)}, nil
}

func (s *Server) BatchGetProfiles(ctx context.Context, req *ledgerv1.BatchGetProfilesRequest) (*ledgerv1.BatchGetProfilesResponse, error) {
	ids := make([]uuid.UUID, 0, len(req.GetUserIds()))

	for _, raw := range req.GetUserIds() {
		id, err := uuid.Parse(raw)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "user id")
		}
		ids = append(ids, id)
	}

	rows, err := s.Store.Profiles(ctx, ids)

	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	out := make([]*ledgerv1.Profile, 0, len(rows))
	for _, row := range rows {
		out = append(out, toProfile(row))
	}

	return &ledgerv1.BatchGetProfilesResponse{Profiles: out}, nil
}

func (s *Server) ListWallets(ctx context.Context, req *ledgerv1.ListWalletsRequest) (*ledgerv1.ListWalletsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	rows, err := s.Store.Wallets(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	out := make([]*ledgerv1.Wallet, 0, len(rows))
	for _, row := range rows {
		out = append(out, toWallet(row))
	}
	return &ledgerv1.ListWalletsResponse{Wallets: out}, nil
}

func (s *Server) GetDepositAddress(ctx context.Context, req *ledgerv1.GetDepositAddressRequest) (*ledgerv1.GetDepositAddressResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	row, err := s.Store.Wallet(ctx, userID, req.GetAssetId())
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "wallet not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	return &ledgerv1.GetDepositAddressResponse{Wallet: toWallet(row)}, nil
}

func toProfile(row model.Profile) *ledgerv1.Profile {
	return &ledgerv1.Profile{
		UserId:      row.UserID.String(),
		Email:       row.Email,
		DisplayName: row.DisplayName,
		Scope:       row.Scope,
	}
}

func toWallet(row model.Wallet) *ledgerv1.Wallet {
	return &ledgerv1.Wallet{
		Id:              row.ID.String(),
		UserId:          row.UserID.String(),
		AssetId:         row.AssetID,
		Address:         row.Address,
		LedgerAccountId: row.LedgerAccountID.String(),
	}
}
