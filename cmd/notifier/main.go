package main

import (
	"context"
	"time"

	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/notifier/consume"
	"github.com/luke-h1/ledger/internal/notifier/note"
	"github.com/luke-h1/ledger/internal/notifier/rpc"
	"github.com/luke-h1/ledger/internal/platform/bootstrap"
	"github.com/luke-h1/ledger/internal/platform/config"
	"github.com/luke-h1/ledger/internal/platform/db"
	"google.golang.org/grpc"
)

const dedupeRetention = 7 * 24 * time.Hour

func main() {
	gdb := bootstrap.OpenDB("DATABASE_URL", "notifier")
	svc := &note.Service{DB: gdb}
	brokers := config.List("KAFKA_BROKERS")
	bootstrap.Run(bootstrap.Options{
		Name: "notifier",
		Register: func(gs *grpc.Server) {
			ledgerv1.RegisterNotifierServiceServer(gs, &rpc.Server{Svc: svc})
		},
		Workers: []func(context.Context){
			func(ctx context.Context) { consume.Run(ctx, svc, brokers) },
			bootstrap.Drain("processed_events", 10*time.Minute, svc.PruneOlderThan(dedupeRetention)),
		},
		Ready: []bootstrap.Check{db.Ping(gdb)},
	})
}
