package rpc

import (
	"context"
	"errors"

	ledgerv1 "github.com/luke-h1/ledger/apps/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/apps/services/chainsim/internal/sim"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	ledgerv1.UnimplementedChainSimServiceServer
	Sim *sim.Service
}

func (s *Server) Mine(ctx context.Context, req *ledgerv1.MineRequest) (*ledgerv1.MineResponse, error) {
	height, hash, err := s.Sim.Mine(ctx, req.GetAssetId(), int(req.GetCount()))
	if err != nil {
		return nil, status.Error(codes.Internal, "internal_error")
	}

	return &ledgerv1.MineResponse{Height: height, Hash: hash}, nil
}

func (s *Server) Send(ctx context.Context, req *ledgerv1.SendRequest) (*ledgerv1.SendResponse, error) {
	amount, err := decimal.NewFromString(req.GetAmount())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "amount")
	}

	txID, err := s.Sim.Send(ctx, req.GetAssetId(), req.GetFromAddress(), req.GetToAddress(), amount)

	if errors.Is(err, sim.ErrInsufficient) {
		return nil, status.Error(codes.FailedPrecondition, sim.ErrInsufficient.Error())
	}

	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	return &ledgerv1.SendResponse{TxId: txID, Status: "broadcast"}, nil
}

func (s *Server) ForceReorg(ctx context.Context, req *ledgerv1.ForceReorgRequest) (*ledgerv1.ForceReorgResponse, error) {
	height, hash, err := s.Sim.Reorg(ctx, req.GetAssetId(), req.GetToHeight())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &ledgerv1.ForceReorgResponse{Height: height, Hash: hash}, nil
}

func (s *Server) GetTip(ctx context.Context, req *ledgerv1.GetTipRequest) (*ledgerv1.GetTipResponse, error) {
	height, hash, err := s.Sim.Tip(ctx, req.GetAssetId())
	if err != nil {
		return nil, status.Error(codes.NotFound, "unknown asset")
	}
	return &ledgerv1.GetTipResponse{Height: height, Hash: hash}, nil
}

func (s *Server) Faucet(ctx context.Context, req *ledgerv1.FaucetRequest) (*ledgerv1.FaucetResponse, error) {
	amount, err := decimal.NewFromString(req.GetAmount())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "amount")
	}
	txID, err := s.Sim.Faucet(ctx, req.GetAssetId(), req.GetToAddress(), amount)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	return &ledgerv1.FaucetResponse{TxId: txID}, nil
}
