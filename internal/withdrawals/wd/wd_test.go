//go:build integration

package wd

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/platform/db"
	"github.com/luke-h1/ledger/internal/platform/idempotency"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

type fakeLedger struct {
	ledgerv1.LedgerServiceClient
}

func (fakeLedger) CreateHold(context.Context, *ledgerv1.CreateHoldRequest, ...grpc.CallOption) (*ledgerv1.CreateHoldResponse, error) {
	return &ledgerv1.CreateHoldResponse{Hold: &ledgerv1.Hold{Id: uuid.NewString()}}, nil
}

func (fakeLedger) SettleHold(context.Context, *ledgerv1.SettleHoldRequest, ...grpc.CallOption) (*ledgerv1.SettleHoldResponse, error) {
	return &ledgerv1.SettleHoldResponse{}, nil
}

type fakeChain struct {
	ledgerv1.ChainSimServiceClient
	sends atomic.Int32
}

func (c *fakeChain) Send(context.Context, *ledgerv1.SendRequest, ...grpc.CallOption) (*ledgerv1.SendResponse, error) {
	c.sends.Add(1)
	return &ledgerv1.SendResponse{TxId: uuid.NewString()}, nil
}

func TestConcurrentCreateWithSameKeySendsOnce(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	require.NotEmpty(t, dsn, "DATABASE_URL comes from .env; run through make test-integration")
	gdb, err := db.Open(t.Context(), dsn, "withdrawals", 4)
	require.NoError(t, err)
	chain := &fakeChain{}
	svc := &Service{DB: gdb, Ledger: fakeLedger{}, Chain: chain}
	userID, key := uuid.New(), uuid.NewString()
	t.Cleanup(func() {
		require.NoError(t, gdb.Where("user_id = ?", userID).Delete(&Withdrawal{}).Error)
		sqlDB, err := gdb.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
	})

	var wg sync.WaitGroup
	var created, replayedOrBusy atomic.Int32
	for range 10 {
		wg.Go(func() {
			_, replayed, err := svc.Create(t.Context(), userID, "FAKEUSD", "addr", key, "hash", decimal.NewFromInt(5), false)
			switch {
			case err == nil && !replayed:
				created.Add(1)
			case replayed || errors.Is(err, ErrInProgress):
				replayedOrBusy.Add(1)
			default:
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
	wg.Wait()

	require.Equal(t, int32(1), chain.sends.Load())
	require.Equal(t, int32(1), created.Load())
	require.Equal(t, int32(9), replayedOrBusy.Load())

	row, replayed, err := svc.Create(t.Context(), userID, "FAKEUSD", "addr", key, "hash", decimal.NewFromInt(5), false)
	require.NoError(t, err)
	require.True(t, replayed)
	require.Equal(t, "settled", row.Status)

	_, _, err = svc.Create(t.Context(), userID, "FAKEUSD", "addr", key, "other", decimal.NewFromInt(5), false)
	require.ErrorIs(t, err, idempotency.ErrHashMismatch)
}
