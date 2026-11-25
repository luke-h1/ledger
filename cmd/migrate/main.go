package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5"
	"github.com/luke-h1/ledger/internal/platform/bootstrap"
	"github.com/luke-h1/ledger/internal/platform/config"
	"github.com/luke-h1/ledger/internal/platform/migrate"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		bootstrap.Fatal("migrate", err)
	}
}

func run(ctx context.Context) error {
	migrations, err := migrate.Load(os.DirFS(config.String("MIGRATIONS_DIR")))
	if err != nil {
		return err
	}
	conn, err := pgx.Connect(ctx, config.String("MIGRATE_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()

	n, err := migrate.Up(ctx, conn, migrations)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "migrations done", "applied", n, "total", len(migrations))
	return nil
}
