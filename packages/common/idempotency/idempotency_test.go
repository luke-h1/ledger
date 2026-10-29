package idempotency

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type memStore struct {
	mu   sync.Mutex
	rows map[string]Record
}

func (m *memStore) Get(_ context.Context, key string) (Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	rec, ok := m.rows[key]

	if !ok {
		return Record{}, ErrNotFound
	}
	return rec, nil
}

func (m *memStore) Insert(_ context.Context, rec Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.rows[rec.Key]; ok {
		return errors.New("duplicate")
	}
	if m.rows == nil {
		m.rows = map[string]Record{}
	}
	m.rows[rec.Key] = rec
	return nil
}

func TestExecuteReplayAndConflict(t *testing.T) {
	store := &memStore{rows: map[string]Record{}}
	ctx := context.Background()
	calls := 0

	fn := func() (int, []byte, error) {
		calls++
		return 201, []byte(`{"id": "1"}`), nil
	}

	first, err := Execute(ctx, store, "k", "hash-a", time.Hour, fn)
	require.NoError(t, err)
	require.False(t, first.Replayed)

	second, err := Execute(ctx, store, "k", "hash-a", time.Hour, fn)
	require.NoError(t, err)
	require.True(t, second.Replayed)
	require.Equal(t, 1, calls)

	_, err = Execute(ctx, store, "k", "hash-b", time.Hour, fn)
	require.ErrorIs(t, err, ErrHashMismatch)
}
