package main

import (
	"context"

	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/chainsim/rpc"
	"github.com/luke-h1/ledger/internal/chainsim/sim"
	"github.com/luke-h1/ledger/internal/platform/bootstrap"
	"github.com/luke-h1/ledger/internal/platform/db"
	"google.golang.org/grpc"
)

func main() {
	gdb := bootstrap.OpenDB("DATABASE_URL", "chain")
	engine := sim.New(gdb)
	if err := engine.Ensure(context.Background()); err != nil {
		bootstrap.Fatal("chain seed", err)
	}
	bootstrap.Run(bootstrap.Options{
		Name: "chainsim",
		Register: func(gs *grpc.Server) {
			ledgerv1.RegisterChainSimServiceServer(gs, &rpc.Server{Sim: engine})
		},
		Ready: []bootstrap.Check{db.Ping(gdb)},
	})
}
