package db

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	connMaxLifetime = 30 * time.Minute
	connMaxIdleTime = 5 * time.Minute
	pingAttempts    = 20
	pingTimeout     = 2 * time.Second
	pingInterval    = 500 * time.Millisecond
)

func Open(ctx context.Context, dsn, schema string, maxOpen int) (*gorm.DB, error) {
	scoped, err := withSearchPath(dsn, schema)
	if err != nil {
		return nil, err
	}
	db, err := gorm.Open(postgres.Open(scoped), &gorm.Config{
		SkipDefaultTransaction: true,
		Logger:                 logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}

	sqlDb, err := db.DB()
	if err != nil {
		return nil, err
	}

	maxOpen = max(maxOpen, 1)
	sqlDb.SetMaxOpenConns(maxOpen)
	sqlDb.SetMaxIdleConns(maxOpen)
	sqlDb.SetConnMaxLifetime(connMaxLifetime)
	sqlDb.SetConnMaxIdleTime(connMaxIdleTime)

	if err := waitForPing(ctx, sqlDb); err != nil {
		_ = sqlDb.Close()
		return nil, err
	}
	return db, nil
}

func waitForPing(ctx context.Context, sqlDb *sql.DB) error {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()

	var last error
	for range pingAttempts {
		pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
		last = sqlDb.PingContext(pingCtx)
		cancel()
		if last == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
	return last
}

func withSearchPath(dsn, schema string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func Ping(gdb *gorm.DB) func(context.Context) error {
	return func(ctx context.Context) error {
		sqlDb, err := gdb.DB()
		if err != nil {
			return err
		}
		return sqlDb.PingContext(ctx)
	}
}

func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
