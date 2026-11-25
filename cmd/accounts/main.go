package main

import (
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/accounts/rpc"
	"github.com/luke-h1/ledger/internal/accounts/store"
	"github.com/luke-h1/ledger/internal/platform/bootstrap"
	"github.com/luke-h1/ledger/internal/platform/db"
	"google.golang.org/grpc"
)

func main() {
	gdb := bootstrap.OpenDB("DATABASE_URL", "accounts")
	bootstrap.Run(bootstrap.Options{
		Name: "accounts",
		Register: func(gs *grpc.Server) {
			ledgerv1.RegisterAccountsServiceServer(gs, &rpc.Server{Store: store.New(gdb)})
		},
		Ready: []bootstrap.Check{db.Ping(gdb)},
	})
}
