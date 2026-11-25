package main

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/auth/authn"
	"github.com/luke-h1/ledger/internal/auth/lockout"
	"github.com/luke-h1/ledger/internal/auth/rpc"
	"github.com/luke-h1/ledger/internal/auth/store"
	"github.com/luke-h1/ledger/internal/platform/bootstrap"
	"github.com/luke-h1/ledger/internal/platform/config"
	"github.com/luke-h1/ledger/internal/platform/db"
	"github.com/luke-h1/ledger/internal/platform/redisclient"
	"google.golang.org/grpc"
)

const refreshRetention = 24 * time.Hour

func main() {
	gdb := bootstrap.OpenDB("DATABASE_URL", "auth")
	rdb := bootstrap.OpenRedis()
	hasher, err := authn.NewHasher()
	if err != nil {
		bootstrap.Fatal("hasher", err)
	}
	issuer, err := authn.NewIssuer(config.String("AUTH_ED25519_SEED"), config.String("JWT_KID"), config.String("JWT_ISSUER"), config.Duration("ACCESS_TTL"))
	if err != nil {
		bootstrap.Fatal("issuer", err)
	}
	st := store.New(gdb)
	svc := authn.New(st, hasher, issuer, lockout.Redis{Client: rdb}, config.Duration("REFRESH_TTL"), config.String("TOTP_DEV_CODE"))
	if err := svc.EnsureAdmin(context.Background(), config.String("ADMIN_EMAIL"), config.String("ADMIN_PASSWORD"), "Admin"); err != nil {
		bootstrap.Fatal("admin seed", err)
	}
	bootstrap.Run(bootstrap.Options{
		Name: "auth",
		Register: func(gs *grpc.Server) {
			ledgerv1.RegisterAuthServiceServer(gs, &rpc.Server{Auth: svc})
		},
		Ready: []bootstrap.Check{db.Ping(gdb), redisclient.Ping(rdb)},
		Workers: []func(context.Context){
			bootstrap.Drain("refresh_tokens", 10*time.Minute, func(ctx context.Context) (int64, error) {
				return st.PruneRefresh(ctx, time.Now().Add(-refreshRetention))
			}),
		},
		Mount: func(r chi.Router) {
			jwks := issuer.JWKS()
			r.Get("/.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Cache-Control", "public, max-age=60")
				_, _ = w.Write(jwks)
			})
		},
	})
}
