//go:build integration

package db

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpenSetsSearchPathOverAnyInTheDSN(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	require.NotEmpty(t, dsn, "DATABASE_URL comes from .env; run through make test-integration")
	for _, url := range []string{dsn, dsn + "&search_path=public"} {
		gdb, err := Open(t.Context(), url, "withdrawals", 1)
		require.NoError(t, err)
		var path string
		require.NoError(t, gdb.Raw("SHOW search_path").Scan(&path).Error)
		require.Equal(t, "withdrawals", path)
		sqlDB, err := gdb.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
	}
}
