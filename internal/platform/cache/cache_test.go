package cache

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/singleflight"
)

func newRedis(t *testing.T) (*miniredis.Miniredis, *Redis) {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: -1, DialTimeout: 100 * time.Millisecond})
	t.Cleanup(func() { _ = client.Close() })
	return mr, NewRedis(client)
}

func TestLocalServesHitsWithoutRedis(t *testing.T) {
	mr, kv := newRedis(t)
	local := NewLocal(kv, time.Minute, 8)
	ctx := t.Context()
	require.NoError(t, local.Set(ctx, "price:BTC", "1", time.Minute))

	mr.Close()
	got, ok, err := local.Get(ctx, "price:BTC")
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "1", got)
}

func TestLocalEntryExpiresAndReadsRedisAgain(t *testing.T) {
	mr, kv := newRedis(t)
	local := NewLocal(kv, 20*time.Millisecond, 8)
	ctx := t.Context()
	require.NoError(t, local.Set(ctx, "k", "old", time.Minute))
	require.NoError(t, mr.Set("k", "new"))

	require.Eventually(t, func() bool {
		got, _, err := local.Get(ctx, "k")
		return err == nil && got == "new"
	}, time.Second, 5*time.Millisecond)
}

func TestLocalKeepsAtMostMaxEntries(t *testing.T) {
	mr, kv := newRedis(t)
	local := NewLocal(kv, time.Minute, 2)
	ctx := t.Context()
	for _, k := range []string{"a", "b", "c", "d"} {
		require.NoError(t, local.Set(ctx, k, k, time.Minute))
	}
	mr.Close()
	served := 0
	for _, k := range []string{"a", "b", "c", "d"} {
		if _, ok, err := local.Get(ctx, k); ok && err == nil {
			served++
		}
	}
	require.LessOrEqual(t, served, 2)
	got, ok, err := local.Get(ctx, "d")
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "d", got)
}

func TestLocalDelForgetsEntry(t *testing.T) {
	_, kv := newRedis(t)
	local := NewLocal(kv, time.Minute, 8)
	ctx := t.Context()
	require.NoError(t, local.Set(ctx, "k", "v", time.Minute))
	require.NoError(t, local.Del(ctx, "k"))
	_, ok, err := local.Get(ctx, "k")
	require.NoError(t, err)
	require.False(t, ok)
}

func TestServeStaleCoalescesConcurrentMisses(t *testing.T) {
	_, kv := newRedis(t)
	var group singleflight.Group
	var loads atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			got, err := ServeStale(t.Context(), kv, &group, "price:all", time.Minute, time.Minute, func(context.Context) (string, error) {
				loads.Add(1)
				time.Sleep(20 * time.Millisecond)
				return "v", nil
			})
			assert.NoError(t, err)
			assert.Equal(t, "v", got)
		})
	}
	wg.Wait()
	require.Equal(t, int32(1), loads.Load())
}

func TestServeStaleReadsSourceWhenRedisIsDown(t *testing.T) {
	mr, kv := newRedis(t)
	mr.Close()
	var group singleflight.Group
	got, err := ServeStale(t.Context(), kv, &group, "price:all", time.Minute, time.Minute, func(context.Context) (string, error) {
		return "source", nil
	})
	require.NoError(t, err)
	require.Equal(t, "source", got)
}

func TestFillReadsSourceAndWritesNothingWhenAnotherProcessHoldsTheLock(t *testing.T) {
	mr, kv := newRedis(t)
	require.NoError(t, mr.Set("lock:price:all", "1"))
	var group singleflight.Group
	got, err := ServeStale(t.Context(), kv, &group, "price:all", time.Minute, 0, func(context.Context) (string, error) {
		return "source", nil
	})
	require.NoError(t, err)
	require.Equal(t, "source", got)
	require.False(t, mr.Exists("price:all"))
}

func TestServeStaleServesStaleValueWhileItRefreshes(t *testing.T) {
	_, kv := newRedis(t)
	var group singleflight.Group
	ctx := t.Context()
	var version atomic.Int32
	serve := func() int32 {
		v, err := ServeStale(ctx, kv, &group, "price:stale-test", 20*time.Millisecond, time.Minute, func(context.Context) (int32, error) {
			return version.Add(1), nil
		})
		require.NoError(t, err)
		return v
	}

	require.Equal(t, int32(1), serve())
	time.Sleep(30 * time.Millisecond)
	require.Equal(t, int32(1), serve())
	require.Eventually(t, func() bool { return serve() == 2 }, time.Second, 5*time.Millisecond)
}

func TestWriteKeepsValueForFreshPlusStaleWindow(t *testing.T) {
	mr, kv := newRedis(t)
	var group singleflight.Group
	_, err := ServeStale(t.Context(), kv, &group, "price:all", 10*time.Second, 20*time.Second, func(context.Context) (string, error) {
		return "v", nil
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, mr.TTL("price:all"), 30*time.Second)
}

func TestRedisDelRemovesEveryKey(t *testing.T) {
	mr, kv := newRedis(t)
	require.NoError(t, mr.Set("a", "1"))
	require.NoError(t, mr.Set("b", "2"))
	require.NoError(t, kv.Del(t.Context(), "a", "b"))
	require.False(t, mr.Exists("a"))
	require.False(t, mr.Exists("b"))
}
