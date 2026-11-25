package main

import (
	"context"
	"time"

	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/ledger/relay"
	"github.com/luke-h1/ledger/internal/ledger/rpc"
	"github.com/luke-h1/ledger/internal/ledger/store"
	"github.com/luke-h1/ledger/internal/platform/bootstrap"
	"github.com/luke-h1/ledger/internal/platform/config"
	"github.com/luke-h1/ledger/internal/platform/db"
	"google.golang.org/grpc"
)

func main() {
	gdb := bootstrap.OpenDB("DATABASE_URL", "ledger")
	ledgerStore := store.New(gdb, bootstrap.OpenDB("DATABASE_REPLICA_URL", "ledger"))
	bootstrap.Run(bootstrap.Options{
		Name: "ledger",
		Register: func(gs *grpc.Server) {
			ledgerv1.RegisterLedgerServiceServer(gs, &rpc.Server{Store: ledgerStore})
		},
		Workers: []func(context.Context){
			func(ctx context.Context) { relay.Run(ctx, gdb, config.List("KAFKA_BROKERS")) },
			bootstrap.Drain("idempotency_keys", time.Minute, ledgerStore.PurgeExpiredKeys),
		},
		Ready: []bootstrap.Check{db.Ping(gdb)},
	})
}
