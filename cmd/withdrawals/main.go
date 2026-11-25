package main

import (
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/platform/bootstrap"
	"github.com/luke-h1/ledger/internal/platform/db"
	"github.com/luke-h1/ledger/internal/withdrawals/rpc"
	"github.com/luke-h1/ledger/internal/withdrawals/wd"
	"google.golang.org/grpc"
)

func main() {
	gdb := bootstrap.OpenDB("DATABASE_URL", "withdrawals")
	svc := &wd.Service{
		DB:     gdb,
		Ledger: ledgerv1.NewLedgerServiceClient(bootstrap.Dial("LEDGER_GRPC_ADDR")),
		Chain:  ledgerv1.NewChainSimServiceClient(bootstrap.Dial("CHAINSIM_GRPC_ADDR")),
	}
	bootstrap.Run(bootstrap.Options{
		Name: "withdrawals",
		Register: func(gs *grpc.Server) {
			ledgerv1.RegisterWithdrawalServiceServer(gs, &rpc.Server{Svc: svc})
		},
		Ready: []bootstrap.Check{db.Ping(gdb)},
	})
}
