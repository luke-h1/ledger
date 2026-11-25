package http

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/luke-h1/ledger/internal/platform/idempotency"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	maxBodyBytes = 1 << 20

	headerIdempotencyKey = "Idempotency-Key"
	headerMinSequence    = "X-Ledger-Min-Sequence"
	headerSequence       = "X-Ledger-Sequence"
)

type problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
}

var problemSlugs = map[int]string{
	http.StatusBadRequest:      "bad-request",
	http.StatusUnauthorized:    "unauthorized",
	http.StatusForbidden:       "forbidden",
	http.StatusNotFound:        "not-found",
	http.StatusConflict:        "conflict",
	http.StatusTooManyRequests: "locked",
}

var grpcStatus = map[codes.Code]int{
	codes.Unauthenticated:    http.StatusUnauthorized,
	codes.PermissionDenied:   http.StatusForbidden,
	codes.AlreadyExists:      http.StatusConflict,
	codes.FailedPrecondition: http.StatusConflict,
	codes.InvalidArgument:    http.StatusBadRequest,
	codes.NotFound:           http.StatusNotFound,
	codes.ResourceExhausted:  http.StatusTooManyRequests,
	codes.Unavailable:        http.StatusServiceUnavailable,
	codes.DeadlineExceeded:   http.StatusGatewayTimeout,
}

func (s *Server) problem(w http.ResponseWriter, code int, detail string) {
	slug, ok := problemSlugs[code]
	if !ok {
		slug = "error"
	}
	encode(w, code, "application/problem+json", problem{
		Type: s.PublicURL + "/problems/" + slug, Title: http.StatusText(code), Status: code, Detail: detail,
	})
}

func (s *Server) internalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "gateway", "path", r.URL.Path, "err", err.Error())
	s.problem(w, http.StatusInternalServerError, "internal error")
}

func (s *Server) writeGRPC(w http.ResponseWriter, r *http.Request, err error) {
	st, _ := status.FromError(err)
	code, ok := grpcStatus[st.Code()]
	if !ok {
		s.internalError(w, r, err)
		return
	}
	s.problem(w, code, st.Message())
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	encode(w, code, "application/json", v)
}

func encode(w http.ResponseWriter, code int, contentType string, v any) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func items[T any](rows []T) []T {
	if rows == nil {
		return []T{}
	}
	return rows
}

func (s *Server) decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	body, ok := s.readBody(w, r)
	return ok && s.unmarshal(w, body, dst)
}

type command struct {
	key  string
	hash string
}

func (s *Server) readCommand(w http.ResponseWriter, r *http.Request, dst any) (command, bool) {
	key := r.Header.Get(headerIdempotencyKey)
	if key == "" {
		s.problem(w, http.StatusBadRequest, headerIdempotencyKey+" is required")
		return command{}, false
	}
	body, ok := s.readBody(w, r)
	if !ok || !s.unmarshal(w, body, dst) {
		return command{}, false
	}
	return command{key: key, hash: idempotency.Hash([]byte(r.Method), []byte(r.URL.Path), body)}, true
}

func (s *Server) readBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	var tooBig *http.MaxBytesError
	switch {
	case errors.As(err, &tooBig):
		s.problem(w, http.StatusRequestEntityTooLarge, "body is too large")
		return nil, false
	case err != nil:
		s.problem(w, http.StatusBadRequest, "could not read body")
		return nil, false
	}
	return body, true
}

func (s *Server) unmarshal(w http.ResponseWriter, body []byte, dst any) bool {
	if err := json.Unmarshal(body, dst); err != nil {
		s.problem(w, http.StatusBadRequest, "invalid json")
		return false
	}
	return true
}
