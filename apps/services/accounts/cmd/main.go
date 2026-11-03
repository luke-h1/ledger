package main

import (
	"context"
	"log/slog"
	"os"

	ledgerv1 "github.com/luke-h1/ledger/apps/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/packages/common/bootstrap"
	"github.com/luke-h1/ledger/packages/common/config"
	"github.com/luke-h1/ledger/packages/common/db"
	"github.com/luke-h1/ledger/packages/common/grpcx"
	"github.com/luke-h1/ledger/packages/services/accounts/internal/rpc"
	"github.com/luke-h1/ledger/packages/services/accounts/internal/store"
)

func main() {
	gdb, err := db.Open(context.Background(), config.GetEnv("DATABASE_URL", "postgres://ledger:ledger@localhost:5432/ledger?sslmode=disable"), "accounts")

	if err != nil {
		slog.Error("db", "err", err.Error())
		os.Exit(1)
	}

	grpcServer := grpcx.NewServer(config.GetEnv("SERVICE_TOKEN", ""))
	ledgerv1.RegisterAccountsServiceServer(grpcServer, &rpc.Server{Store: store.New(gdb)})
	bootstrap.Run(bootstrap.Options{Name: "accounts", Server: grpcServer})
}
