package rpc

import (
	"context"
	"errors"

	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/chainsim/sim"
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
		return nil, statusOf(err)
	}
	return &ledgerv1.MineResponse{Height: height, Hash: hash}, nil
}

func (s *Server) Send(ctx context.Context, req *ledgerv1.SendRequest) (*ledgerv1.SendResponse, error) {
	amount, err := decimal.NewFromString(req.GetAmount())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "amount")
	}
	txID, err := s.Sim.Send(ctx, req.GetAssetId(), req.GetFromAddress(), req.GetToAddress(), amount)
	if err != nil {
		return nil, statusOf(err)
	}
	return &ledgerv1.SendResponse{TxId: txID, Status: "broadcast"}, nil
}

func (s *Server) ForceReorg(ctx context.Context, req *ledgerv1.ForceReorgRequest) (*ledgerv1.ForceReorgResponse, error) {
	height, hash, err := s.Sim.Reorg(ctx, req.GetAssetId(), req.GetToHeight())
	if err != nil {
		return nil, statusOf(err)
	}
	return &ledgerv1.ForceReorgResponse{Height: height, Hash: hash}, nil
}

func (s *Server) GetTip(ctx context.Context, req *ledgerv1.GetTipRequest) (*ledgerv1.GetTipResponse, error) {
	height, hash, err := s.Sim.Tip(ctx, req.GetAssetId())
	if err != nil {
		return nil, statusOf(err)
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
		return nil, statusOf(err)
	}
	return &ledgerv1.FaucetResponse{TxId: txID}, nil
}

func statusOf(err error) error {
	switch {
	case errors.Is(err, sim.ErrInsufficient):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, sim.ErrBadRequest), errors.Is(err, sim.ErrHeightRange):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, sim.ErrUnknownAsset):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
