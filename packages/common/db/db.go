package db

import (
	"context"
	"net/url"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Open(ctx context.Context, dsn, schema string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(withSearchPath(dsn, schema)), &gorm.Config{
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
		Logger:                 logger.Default.LogMode(logger.Warn),
	})

	if err != nil {
		return nil, err
	}

	sqlDb, err := db.DB()

	if err != nil {
		return nil, err
	}

	sqlDb.SetMaxOpenConns(10)
	sqlDb.SetMaxIdleConns(5)
	sqlDb.SetConnMaxLifetime(30 * time.Minute)

	var last error

	for range 20 {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		last = sqlDb.PingContext(pingCtx)
		cancel()

		if last == nil {
			return db, nil
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()

		case <-time.After(500 * time.Millisecond):
		}

	}
	return nil, last
}

func withSearchPath(dsn, schema string) string {
	if schema == "" {
		return dsn
	}

	u, err := url.Parse(dsn)
	if err != nil {
		return dsn
	}

	q := u.Query()
	opt := q.Get("options")
	searchPath := "-csearch_path=" + schema

	if opt == "" {
		q.Set("options", searchPath)
	} else if !strings.Contains(opt, "search_path") {
		q.Set("options", opt+" "+searchPath)
	}
	u.RawQuery = q.Encode()
	return u.String()
}
