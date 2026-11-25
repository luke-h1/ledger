package main

import (
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/platform/bootstrap"
	"github.com/luke-h1/ledger/internal/prices/rpc"
	"google.golang.org/grpc"
)

func main() {
	bootstrap.Run(bootstrap.Options{
		Name: "prices",
		Register: func(gs *grpc.Server) {
			ledgerv1.RegisterPriceServiceServer(gs, rpc.New())
		},
	})
}
