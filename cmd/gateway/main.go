package main

import (
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/gateway/http"
	"github.com/luke-h1/ledger/internal/gateway/jwtv"
	"github.com/luke-h1/ledger/internal/platform/bootstrap"
	"github.com/luke-h1/ledger/internal/platform/cache"
	"github.com/luke-h1/ledger/internal/platform/config"
	"github.com/luke-h1/ledger/internal/platform/redisclient"
)

func main() {
	rdb := bootstrap.OpenRedis()
	kv := cache.NewRedis(rdb)
	api := &http.Server{
		Auth:        ledgerv1.NewAuthServiceClient(bootstrap.Dial("AUTH_GRPC_ADDR")),
		Accounts:    ledgerv1.NewAccountsServiceClient(bootstrap.Dial("ACCOUNTS_GRPC_ADDR")),
		Ledger:      ledgerv1.NewLedgerServiceClient(bootstrap.Dial("LEDGER_GRPC_ADDR")),
		Prices:      ledgerv1.NewPriceServiceClient(bootstrap.Dial("PRICES_GRPC_ADDR")),
		Chain:       ledgerv1.NewChainSimServiceClient(bootstrap.Dial("CHAINSIM_GRPC_ADDR")),
		Watcher:     ledgerv1.NewChainWatcherServiceClient(bootstrap.Dial("CHAINWATCHER_GRPC_ADDR")),
		Withdrawals: ledgerv1.NewWithdrawalServiceClient(bootstrap.Dial("WITHDRAWALS_GRPC_ADDR")),
		Notifier:    ledgerv1.NewNotifierServiceClient(bootstrap.Dial("NOTIFIER_GRPC_ADDR")),
		Documents:   ledgerv1.NewDocumentsServiceClient(bootstrap.Dial("DOCUMENTS_GRPC_ADDR")),
		Verifier:    jwtv.New(config.String("JWKS_URL"), config.String("JWT_ISSUER")),
		Tickets:     kv,
		Catalog:     cache.NewLocal(kv, 2*time.Second, 256),
		PublicURL:   strings.TrimRight(config.String("LEDGER_API_URL"), "/"),
		CORSOrigin:  config.String("CORS_ORIGIN"),
		Secure:      config.Bool("COOKIE_SECURE"),
		RefreshTTL:  config.Duration("REFRESH_TTL"),
	}
	bootstrap.Run(bootstrap.Options{
		Name:  "gateway",
		Ready: []bootstrap.Check{redisclient.Ping(rdb)},
		Mount: func(r chi.Router) {
			r.Mount("/", api.Router())
		},
	})
}
