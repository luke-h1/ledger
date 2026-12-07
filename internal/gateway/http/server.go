package http

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/graphql-go/graphql"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/auth/claims"
	"github.com/luke-h1/ledger/internal/gateway/jwtv"
	"github.com/luke-h1/ledger/internal/platform/cache"
	"golang.org/x/sync/singleflight"
)

const assetPage = 100

type claimsKey struct{}

type Server struct {
	Auth        ledgerv1.AuthServiceClient
	Accounts    ledgerv1.AccountsServiceClient
	Ledger      ledgerv1.LedgerServiceClient
	Prices      ledgerv1.PriceServiceClient
	Chain       ledgerv1.ChainSimServiceClient
	Watcher     ledgerv1.ChainWatcherServiceClient
	Withdrawals ledgerv1.WithdrawalServiceClient
	Notifier    ledgerv1.NotifierServiceClient
	Documents   ledgerv1.DocumentsServiceClient
	Verifier    *jwtv.Verifier
	Tickets     cache.KV
	Catalog     cache.KV
	PublicURL   string
	CORSOrigin  string
	Secure      bool
	RefreshTTL  time.Duration
	priceFills  singleflight.Group
	schemaOnce  sync.Once
	gqlSchema   graphql.Schema
	gqlErr      error
	specOnce    sync.Once
	spec        []byte
	specErr     error
}

func (s *Server) Router() chi.Router {
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{s.CORSOrigin},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", headerIdempotencyKey, headerMinSequence},
		ExposedHeaders:   []string{headerSequence},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Get("/openapi.json", s.openAPI)
	r.Get("/docs", s.docs)
	r.Get("/v1/prices", s.listPrices)
	r.Get("/v1/prices/{asset}", s.getPrice)
	r.Get("/v1/assets", s.listAssets)
	r.Post("/v1/auth/signup", s.signup)
	r.Post("/v1/auth/login", s.login)
	r.Post("/v1/auth/refresh", s.refresh)
	r.Post("/v1/auth/logout", s.logout)
	r.Get("/v1/graphql", s.graphql)
	r.Post("/v1/graphql", s.graphql)
	r.Get("/v1/events/stream", s.streamEvents)
	r.Group(func(r chi.Router) {
		r.Use(s.requireAuth)
		r.Get("/v1/me", s.me)
		r.Get("/v1/transfers", s.listTransfers)
		r.Post("/v1/transfers", s.createTransfer)
		r.Get("/v1/balances", s.listBalances)
		r.Get("/v1/entries", s.listEntries)
		r.Post("/v1/auth/step-up", s.stepUp)
		r.Post("/v1/auth/totp/setup", s.setupTOTP)
		r.Post("/v1/auth/totp/confirm", s.confirmTOTP)
		r.Post("/v1/faucet", s.faucet)
		r.Get("/v1/deposits", s.listDeposits)
		r.Post("/v1/withdrawals", s.createWithdrawal)
		r.Get("/v1/withdrawals", s.listWithdrawals)
		r.Get("/v1/documents", s.listDocuments)
		r.Post("/v1/documents", s.createDocument)
		r.Post("/v1/devices", s.registerDevice)
		r.Get("/v1/events", s.listEvents)
		r.Post("/v1/events/ticket", s.eventTicket)
		r.Group(func(r chi.Router) {
			r.Use(s.requireAdmin)
			r.Post("/v1/admin/cache/purge", s.purgeCache)
			r.Post("/v1/admin/mint", s.adminMint)
		})
	})
	return r
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r)
		if !ok {
			s.problem(w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		c, err := s.Verifier.Parse(r.Context(), token)
		if err != nil {
			s.problem(w, http.StatusUnauthorized, "invalid token")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, c)))
	})
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if claimsFrom(r.Context()).Scope != claims.ScopeAdmin {
			s.problem(w, http.StatusForbidden, "admin scope required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func claimsFrom(ctx context.Context) *claims.Claims {
	if c, ok := ctx.Value(claimsKey{}).(*claims.Claims); ok {
		return c
	}
	return &claims.Claims{}
}

func userID(r *http.Request) string {
	return claimsFrom(r.Context()).Subject
}

func bearerToken(r *http.Request) (string, bool) {
	return strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
}

func (s *Server) purgeCache(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get(headerIdempotencyKey) == "" {
		s.problem(w, http.StatusBadRequest, headerIdempotencyKey+" is required")
		return
	}
	assets, err := s.allAssets(r.Context())
	if err != nil {
		s.writeGRPC(w, r, err)
		return
	}
	keys := make([]string, 0, len(assets)+1)
	keys = append(keys, keyPrices)
	for _, asset := range assets {
		keys = append(keys, keyPrice(asset.GetId()))
	}
	if err := s.Catalog.Del(r.Context(), keys...); err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, purgeResult{Purged: true, Keys: keys})
}

func (s *Server) allAssets(ctx context.Context) ([]*ledgerv1.Asset, error) {
	var out []*ledgerv1.Asset
	for page := int32(1); ; page++ {
		res, err := s.Ledger.ListAssets(ctx, &ledgerv1.ListAssetsRequest{Page: page, Limit: assetPage})
		if err != nil {
			return nil, err
		}
		out = append(out, res.GetAssets()...)
		if len(res.GetAssets()) == 0 || int64(len(out)) >= res.GetTotalCount() {
			return out, nil
		}
	}
}
