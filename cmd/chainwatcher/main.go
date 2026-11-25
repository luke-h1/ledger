package main

import (
	"context"

	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/chainwatcher/rpc"
	"github.com/luke-h1/ledger/internal/chainwatcher/watch"
	"github.com/luke-h1/ledger/internal/platform/bootstrap"
	"github.com/luke-h1/ledger/internal/platform/db"
	"google.golang.org/grpc"
)

func main() {
	watchDB := bootstrap.OpenDB("DATABASE_URL", "watcher")
	chainDB := bootstrap.OpenDB("DATABASE_URL", "chain")
	accountsDB := bootstrap.OpenDB("DATABASE_URL", "accounts")
	loop := &watch.Loop{
		Watch:    watchDB,
		Chain:    chainDB,
		Accounts: accountsDB,
		Ledger:   ledgerv1.NewLedgerServiceClient(bootstrap.Dial("LEDGER_GRPC_ADDR")),
	}
	bootstrap.Run(bootstrap.Options{
		Name: "chainwatcher",
		Register: func(gs *grpc.Server) {
			ledgerv1.RegisterChainWatcherServiceServer(gs, &rpc.Server{Loop: loop})
		},
		Workers: []func(context.Context){loop.Run},
		Ready:   []bootstrap.Check{db.Ping(watchDB), db.Ping(chainDB), db.Ping(accountsDB)},
	})
}
