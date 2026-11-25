package rpc

import (
	"context"
	"time"

	"github.com/google/uuid"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/notifier/note"
	"github.com/luke-h1/ledger/internal/platform/pagination"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	ledgerv1.UnimplementedNotifierServiceServer
	Svc *note.Service
}

func (s *Server) ListEvents(ctx context.Context, req *ledgerv1.ListEventsRequest) (*ledgerv1.ListEventsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	rows, err := s.Svc.List(ctx, userID, req.GetSinceSequence(), pagination.ClampLimit(req.GetLimit()))
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	out := make([]*ledgerv1.UserEvent, 0, len(rows))
	for _, row := range rows {
		out = append(out, &ledgerv1.UserEvent{
			Id: row.ID.String(), UserId: row.UserID.String(), Sequence: row.Sequence, Type: row.Type,
			PayloadJson: string(row.Payload), CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339Nano),
		})
	}
	return &ledgerv1.ListEventsResponse{Events: out}, nil
}

func (s *Server) RegisterDevice(ctx context.Context, req *ledgerv1.RegisterDeviceRequest) (*ledgerv1.RegisterDeviceResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	if req.GetPlatform() == "" || req.GetToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "platform and token are required")
	}
	device, err := s.Svc.RegisterDevice(ctx, userID, req.GetPlatform(), req.GetToken())
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	return &ledgerv1.RegisterDeviceResponse{Id: device.ID.String()}, nil
}
