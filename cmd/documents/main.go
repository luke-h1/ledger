package main

import (
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/documents/doc"
	"github.com/luke-h1/ledger/internal/documents/rpc"
	"github.com/luke-h1/ledger/internal/platform/bootstrap"
	"github.com/luke-h1/ledger/internal/platform/config"
	"github.com/luke-h1/ledger/internal/platform/db"
	"google.golang.org/grpc"
)

func main() {
	gdb := bootstrap.OpenDB("DATABASE_URL", "documents")
	svc := &doc.Service{DB: gdb, Blob: blob()}
	bootstrap.Run(bootstrap.Options{
		Name: "documents",
		Register: func(gs *grpc.Server) {
			ledgerv1.RegisterDocumentsServiceServer(gs, &rpc.Server{Svc: svc})
		},
		Ready: []bootstrap.Check{db.Ping(gdb)},
	})
}

func blob() doc.Blob {
	endpoint := config.Optional("MINIO_ENDPOINT")
	if endpoint == "" {
		return doc.DirBlob{Dir: config.String("DOCUMENT_DIR")}
	}
	b, err := doc.NewMinIOBlob(endpoint, config.String("MINIO_ACCESS_KEY"), config.String("MINIO_SECRET_KEY"), config.String("MINIO_BUCKET"))
	if err != nil {
		bootstrap.Fatal("minio", err)
	}
	return b
}
