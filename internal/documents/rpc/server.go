package rpc

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/documents/doc"
	"github.com/luke-h1/ledger/internal/platform/pagination"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	ledgerv1.UnimplementedDocumentsServiceServer
	Svc *doc.Service
}

func (s *Server) CreateDocument(ctx context.Context, req *ledgerv1.CreateDocumentRequest) (*ledgerv1.CreateDocumentResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	row, replayed, err := s.Svc.Create(ctx, userID, req.GetType(), req.GetPeriod(), req.GetIdempotencyKey())
	if errors.Is(err, doc.ErrBadInput) {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	return &ledgerv1.CreateDocumentResponse{Document: toProto(row), Replayed: replayed}, nil
}

func (s *Server) GetDocument(ctx context.Context, req *ledgerv1.GetDocumentRequest) (*ledgerv1.GetDocumentResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "id")
	}
	row, err := s.Svc.Get(ctx, userID, id)
	if errors.Is(err, doc.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "document not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	return &ledgerv1.GetDocumentResponse{Document: toProto(row)}, nil
}

func (s *Server) ListDocuments(ctx context.Context, req *ledgerv1.ListDocumentsRequest) (*ledgerv1.ListDocumentsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user id")
	}
	limit := pagination.ClampLimit(req.GetLimit())
	rows, err := s.Svc.List(ctx, userID, limit)
	if err != nil {
		return nil, status.Error(codes.Internal, "internal error")
	}
	out := make([]*ledgerv1.Document, 0, len(rows))
	for _, row := range rows {
		out = append(out, toProto(row))
	}
	return &ledgerv1.ListDocumentsResponse{Documents: out}, nil
}

func toProto(row doc.Document) *ledgerv1.Document {
	return &ledgerv1.Document{
		Id: row.ID.String(), UserId: row.UserID.String(), Type: row.Type, Period: row.Period,
		Status: row.Status, Sha256: row.SHA256, Sequence: row.Sequence, CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}
