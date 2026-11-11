package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	ledgerv1 "github.com/luke-h1/ledger/apps/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/apps/services/auth/internal/authn"
	"github.com/luke-h1/ledger/apps/services/auth/internal/lockout"
	"github.com/luke-h1/ledger/apps/services/auth/internal/rpc"
	"github.com/luke-h1/ledger/apps/services/auth/internal/store"
	"github.com/luke-h1/ledger/packages/common/bootstrap"
	"github.com/luke-h1/ledger/packages/common/cache"
	"github.com/luke-h1/ledger/packages/common/config"
	"github.com/luke-h1/ledger/packages/common/db"
	"github.com/luke-h1/ledger/packages/common/grpcx"
	"github.com/luke-h1/ledger/packages/common/redisclient"
	"golang.org/x/sync/singleflight"
)

func main() {
	ctx := context.Background()
	gdb, err := db.Open(ctx, config.GetEnv("DATABASE_URL", "postgres://ledger:ledger@localhost:5432/ledger?sslmode=disable"), "auth")

	if err != nil {
		slog.Error("db", "err", err.Error())
		os.Exit(1)
	}

	rdb := redisclient.Open(config.GetEnv("REDIS_ADDR", "localhost:6379"))
	kv := cache.NewRedis(rdb)
	hasher, err := authn.NewHasher(2, 19*1024, 1)
	if err != nil {
		slog.Error("hasher", "err", err.Error())
		os.Exit(1)
	}

	issuer, err := authn.NewIssuer(
		config.GetEnv("AUTH_ED25519_SEED", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"),
		config.GetEnv("JWT_KID", "dev-1"),
		config.GetEnv("JWT_ISSUER", "https://ledger.local/auth"),
		config.Duration("ACCESS_TTL", 15*time.Minute),
	)

	if err != nil {
		slog.Error("issuer", "err", err.Error())
		os.Exit(1)
	}

	var jwksGroup singleflight.Group
	publishJWKS := func(ctx context.Context) []byte {
		body, err := cache.RefreshAhead(ctx, kv, &jwksGroup, cache.KeyJWKS, time.Minute, 15*time.Second, "", func(context.Context) (json.RawMessage, string, error) {
			return issuer.JWKS(), "", nil
		})

		if err != nil {
			slog.Warn("jwks cache", "err", err.Error())
			return issuer.JWKS()
		}
		return body
	}
	_ = publishJWKS(ctx)
	svc := authn.New(store.New(gdb), hasher, issuer, lockout.Redis{Client: rdb}, config.Duration("REFRESH_TTL", 14*24*time.Hour), config.GetEnv("TOTP_DEV_CODE", "000000"))
	if err := svc.EnsureAdmin(ctx, config.GetEnv("ADMIN_EMAIL", "admin@ledger.local"), config.GetEnv("ADMIN_PASSWORD", "admin-password-dev"), "Admin"); err != nil {
		slog.Error("admin seed", "err", err.Error())
		os.Exit(1)
	}
	gs := grpcx.NewServer(config.GetEnv("SERVICE_TOKEN", ""))
	ledgerv1.RegisterAuthServiceServer(gs, &rpc.Server{Auth: svc})
	bootstrap.Run(bootstrap.Options{
		Name:   "auth",
		Server: gs,
		Mount: func(r chi.Router) {
			r.Get("/.well-known/jwks.json", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Cache-Control", "public, max-age=60")
				_, _ = w.Write(publishJWKS(r.Context()))
			})
		},
	})

}
