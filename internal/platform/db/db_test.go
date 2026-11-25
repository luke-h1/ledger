package db

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func TestOpenRejectsBadDSN(t *testing.T) {
	_, err := Open(t.Context(), "postgres://u:p@h:bad/ledger", "auth", 1)
	require.Error(t, err)
}

func TestIsUniqueViolationSeesWrappedError(t *testing.T) {
	err := fmt.Errorf("insert: %w", &pgconn.PgError{Code: "23505"})
	require.True(t, IsUniqueViolation(err))
	require.False(t, IsUniqueViolation(&pgconn.PgError{Code: "23503"}))
}
