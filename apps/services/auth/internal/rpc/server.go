package rpc

import (
	"context"
	"errors"

	"github.com/google/uuid"
	ledgerv1 "github.com/luke-h1/ledger/apps/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/apps/services/auth/internal/authn"
	"github.com/luke-h1/ledger/apps/services/auth/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	ledgerv1.UnimplementedAuthServiceServer
	Auth *authn.Service
}

func (s *Server) SignUp(ctx context.Context, req *ledgerv1.SignUpRequest) (*ledgerv1.SignUpResponse, error) {
	session, err := s.Auth.SignUp(ctx, req.GetEmail(), req.GetPassword(), req.GetDisplayName(), req.GetClientIp())
	if err != nil {
		return nil, mapErr(err)
	}
	return &ledgerv1.SignUpResponse{Token: pair(session)}, nil
}

func (s *Server) Login(ctx context.Context, req *ledgerv1.LoginRequest) (*ledgerv1.LoginResponse, error) {
	session, err := s.Auth.Login(ctx, req.GetEmail(), req.GetPassword(), req.GetClientIp())
	if err != nil {
		return nil, mapErr(err)
	}
	return &ledgerv1.LoginResponse{Token: pair(session)}, nil
}

func (s *Server) Refresh(ctx context.Context, req *ledgerv1.RefreshRequest) (*ledgerv1.RefreshResponse, error) {
	session, err := s.Auth.Refresh(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, mapErr(err)
	}
	return &ledgerv1.RefreshResponse{Token: pair(session)}, nil
}

func (s *Server) SetupTOTP(ctx context.Context, req *ledgerv1.SetupTOTPRequest) (*ledgerv1.SetupTOTPResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	secret, url, codes, err := s.Auth.SetupTOTP(ctx, userID)
	if err != nil {
		return nil, mapErr(err)
	}
	return &ledgerv1.SetupTOTPResponse{Secret: secret, OtpauthUrl: url, RecoveryCodes: codes}, nil
}

func (s *Server) ConfirmTOTP(ctx context.Context, req *ledgerv1.ConfirmTOTPRequest) (*ledgerv1.ConfirmTOTPResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	if err := s.Auth.ConfirmTOTP(ctx, userID, req.GetCode()); err != nil {
		return nil, mapErr(err)
	}
	return &ledgerv1.ConfirmTOTPResponse{Confirmed: true}, nil
}

func (s *Server) VerifyStepUp(ctx context.Context, req *ledgerv1.VerifyStepUpRequest) (*ledgerv1.VerifyStepUpResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	session, err := s.Auth.VerifyStepUp(ctx, userID, req.GetSessionId(), req.GetCode())
	if err != nil {
		return nil, mapErr(err)
	}
	return &ledgerv1.VerifyStepUpResponse{Token: pair(session)}, nil
}

func (s *Server) GetJWKS(context.Context, *ledgerv1.GetJWKSRequest) (*ledgerv1.GetJWKSResponse, error) {
	return &ledgerv1.GetJWKSResponse{}, nil
}

func (s *Server) Logout(ctx context.Context, req *ledgerv1.LogoutRequest) (*ledgerv1.LogoutResponse, error) {
	if err := s.Auth.Logout(ctx, req.GetRefreshToken()); err != nil {
		return nil, mapErr(err)
	}
	return &ledgerv1.LogoutResponse{}, nil
}

func pair(session authn.Session) *ledgerv1.TokenPair {
	return &ledgerv1.TokenPair{
		AccessToken:  session.AccessToken,
		RefreshToken: session.RefreshToken,
		ExpiresIn:    session.ExpiresIn,
		UserId:       session.User.ID.String(),
		Email:        session.User.Email,
		DisplayName:  session.User.DisplayName,
		Scope:        session.User.Scope,
		SessionId:    session.SessionID,
		TokenType:    "Bearer",
		StepUpAt:     session.StepUpAt,
	}
}

func mapErr(err error) error {
	switch {
	case errors.Is(err, authn.ErrInvalidCredentials), errors.Is(err, authn.ErrRefreshReuse):
		return status.Error(codes.Unauthenticated, authn.ErrInvalidCredentials.Error())
	case errors.Is(err, authn.ErrLocked):
		return status.Error(codes.ResourceExhausted, authn.ErrLocked.Error())
	case errors.Is(err, store.ErrEmailTaken):
		return status.Error(codes.AlreadyExists, "could not create account")
	case errors.Is(err, authn.ErrBadInput):
		return status.Error(codes.InvalidArgument, authn.ErrBadInput.Error())
	case errors.Is(err, authn.ErrBadCode):
		return status.Error(codes.PermissionDenied, authn.ErrBadCode.Error())
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
