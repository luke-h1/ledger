package http

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/coder/websocket"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/platform/pagination"
)

const (
	ticketTTL          = time.Minute
	streamPollInterval = time.Second
	streamBatch        = 50
)

func ticketKey(ticket string) string {
	return "gateway:ticket:" + ticket
}

func (s *Server) listEvents(w http.ResponseWriter, r *http.Request) {
	_, limit, err := pagination.ParseCursor(r.URL.Query())
	if err != nil {
		s.problem(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.Notifier.ListEvents(r.Context(), &ledgerv1.ListEventsRequest{UserId: userID(r), Limit: int32(limit)})
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items(res.GetEvents())})
}

func (s *Server) eventTicket(w http.ResponseWriter, r *http.Request) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		s.internalError(w, r, err)
		return
	}
	ticket := hex.EncodeToString(buf)
	if err := s.Tickets.Set(r.Context(), ticketKey(ticket), userID(r), ticketTTL); err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticket, "expires_in": int64(ticketTTL.Seconds())})
}

func (s *Server) redeemTicket(ctx context.Context, ticket string) (string, bool) {
	if ticket == "" {
		return "", false
	}
	key := ticketKey(ticket)
	user, ok, err := s.Tickets.Get(ctx, key)
	if err != nil || !ok {
		return "", false
	}
	won, err := s.Tickets.SetNX(ctx, key+":used", "1", ticketTTL)
	return user, err == nil && won
}

func (s *Server) streamEvents(w http.ResponseWriter, r *http.Request) {
	user, ok := s.redeemTicket(r.Context(), r.URL.Query().Get("ticket"))
	if !ok {
		s.problem(w, http.StatusUnauthorized, "invalid ticket")
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: s.originPatterns()})
	if err != nil {
		slog.WarnContext(r.Context(), "event stream accept", "err", err.Error())
		return
	}
	defer func() { _ = conn.Close(websocket.StatusNormalClosure, "") }()
	ctx := conn.CloseRead(r.Context())
	poll := time.NewTicker(streamPollInterval)
	defer poll.Stop()
	var since int64
	for {
		res, err := s.Notifier.ListEvents(ctx, &ledgerv1.ListEventsRequest{UserId: user, SinceSequence: since, Limit: streamBatch})
		if err != nil {
			slog.WarnContext(ctx, "event stream list", "err", err.Error())
			return
		}
		for _, event := range res.GetEvents() {
			body, err := json.Marshal(event)
			if err != nil {
				slog.ErrorContext(ctx, "event stream encode", "err", err.Error())
				return
			}
			if err := conn.Write(ctx, websocket.MessageText, body); err != nil {
				return
			}
			since = max(since, event.GetSequence())
		}
		select {
		case <-ctx.Done():
			return
		case <-poll.C:
		}
	}
}

func (s *Server) originPatterns() []string {
	u, err := url.Parse(s.CORSOrigin)
	if err != nil || u.Host == "" {
		return nil
	}
	return []string{u.Host}
}
