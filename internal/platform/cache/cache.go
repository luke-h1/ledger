package cache

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type KV interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	SetNX(ctx context.Context, key, value string, ttl time.Duration) (bool, error)
	Del(ctx context.Context, keys ...string) error
}

type envelope[T any] struct {
	V          T     `json:"v"`
	FreshUntil int64 `json:"fresh_until,omitempty"`
	StaleUntil int64 `json:"stale_until,omitempty"`
}

const lockTTL = 5 * time.Second

var (
	lookups = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "cache_lookups_total",
		Help: "Cache lookups, by key prefix and result (local, hit, stale, miss, error)",
	}, []string{"prefix", "result"})
	coalesced = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "coalesced_requests_total",
		Help: "Calls joined to an in-flight request instead of running again",
	}, []string{"handler"})
)

func read[T any](ctx context.Context, kv KV, key string) (envelope[T], bool, error) {
	raw, ok, err := kv.Get(ctx, key)
	if err != nil || !ok {
		return envelope[T]{}, false, err
	}
	var env envelope[T]
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		return envelope[T]{}, false, nil
	}
	return env, true, nil
}

func write[T any](ctx context.Context, kv KV, key string, env envelope[T], keep time.Duration) error {
	body, err := json.Marshal(env)
	if err != nil {
		return err
	}
	return kv.Set(ctx, key, string(body), keep+jitter(keep))
}

func releaseLock(ctx context.Context, kv KV, lock string) {
	_ = kv.Del(context.WithoutCancel(ctx), lock)
}

func lockKey(key string) string {
	return "lock:" + key
}

func unwrap[T any](key string, out any, err error, shared bool) (T, error) {
	if shared {
		coalesced.WithLabelValues(keyPrefix(key)).Inc()
	}
	if err != nil {
		var zero T
		return zero, err
	}
	loaded, _ := out.(T)
	return loaded, nil
}

func jitter(ttl time.Duration) time.Duration {
	span := ttl / 5
	if span <= 0 {
		return 0
	}
	return time.Duration(rand.Int64N(int64(span) + 1))
}

func keyPrefix(key string) string {
	if i := strings.IndexByte(key, ':'); i >= 0 {
		return key[:i]
	}
	return key
}

func (f freshness) label() string {
	switch f {
	case hit:
		return "hit"
	case stale:
		return "stale"
	default:
		return "miss"
	}
}
