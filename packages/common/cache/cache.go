package cache

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/luke-h1/ledger/packages/common/metrics"
	"golang.org/x/sync/singleflight"
)

type KV interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	SetNX(ctx context.Context, key, value string, ttl time.Duration) (bool, error)
	Del(ctx context.Context, keys ...string) error
}

type envelope struct {
	V          json.RawMessage `json:"v"`
	S          string          `json:"s,omitempty"`
	RefreshAt  int64           `json:"refresh_at,omitempty"`
	FreshUntil int64           `json:"fresh_until,omitempty"`
	StaleUntil int64           `json:"stale_until,omitempty"`
}

var timeNow = time.Now

// Aside returns a cached value whose stamp is at least `minStamp`.
// A miss loads in the foreground. Callers in this process share one load for
// the same key and minStamp. The loader takes a short Redis lock so other
// processes can wait for the fill; if the key is still empty after that wait,
// they load too. The value and its stamp are stored for ttl plus a small jitter.
func Aside[T any](ctx context.Context, kv KV, group *singleflight.Group, key string, ttl time.Duration, minStamp string, load func(context.Context) (T, string, error)) (T, error) {
	if v, ok, err := Get[T](ctx, kv, key, minStamp); err != nil || ok {
		return v, err
	}
	flightKey := key + "|" + minStamp
	out, err, shared := group.Do(flightKey, func() (any, error) {
		if v, ok, err := Get[T](ctx, kv, key, minStamp); err != nil || ok {
			return v, err
		}
		lockKey := "lock:" + key
		won, err := kv.SetNX(ctx, lockKey, "1", 5*time.Second)
		if err != nil {
			return nil, err
		}
		if !won {
			deadline := time.Now().Add(500 * time.Millisecond)
			for time.Now().Before(deadline) {
				if v, ok, err := Get[T](ctx, kv, key, minStamp); err != nil || ok {
					return v, err
				}
				time.Sleep(25 * time.Millisecond)
			}
		} else {
			defer func() { _ = kv.Del(ctx, lockKey) }()
		}
		loaded, stamp, err := load(ctx)
		if err != nil {
			return nil, err
		}
		raw, err := json.Marshal(loaded)
		if err != nil {
			return nil, err
		}
		body, err := json.Marshal(envelope{V: raw, S: stamp})
		if err != nil {
			return nil, err
		}
		if err := kv.Set(ctx, key, string(body), ttl+jitter(ttl)); err != nil {
			return nil, err
		}
		return loaded, nil
	})
	if shared {
		metrics.Coalesced.WithLabelValues(keyPrefix(key)).Inc()
	}
	if err != nil {
		var zero T
		return zero, err
	}
	loaded, ok := out.(T)
	if !ok {
		var zero T
		return zero, nil
	}
	return loaded, nil
}

// Get reads the envelope at key and decodes its value as T.
// A missing key or a KV error comes back with ok false.
// A body that is not an envelope, a stamp older than minStamp, or a value
// that does not decode as T is a miss: ok is false and the error is nil.
func Get[T any](ctx context.Context, kv KV, key, minStamp string) (T, bool, error) {
	var zero T
	raw, ok, err := kv.Get(ctx, key)
	if err != nil || !ok {
		return zero, false, err
	}

	var env envelope
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		return zero, false, nil
	}

	if !stampFresh(env.S, minStamp) {
		return zero, false, nil
	}

	var decoded T
	if err := json.Unmarshal(env.V, &decoded); err != nil {
		return zero, false, nil
	}
	return decoded, true, nil
}

// jitter returns a random duration from 0 through ttl/5.
// Added to a TTL, it spreads expiry so keys written together do not expire together.
// A ttl shorter than 5ns returns 0.
func jitter(ttl time.Duration) time.Duration {
	span := ttl / 5
	if span <= 0 {
		return 0
	}

	return time.Duration(rand.Int64N(int64(span) + 1))
}

// stampFresh reports whether cached is still new enough for want.
// An empty want accepts any stamp. Two integers compare numerically, so "9"
// is older than "10". Anything else must match exactly.
func stampFresh(cached, want string) bool {
	if want == "" {
		return true
	}
	ci, err1 := strconv.ParseInt(cached, 10, 64)
	wi, err2 := strconv.ParseInt(want, 10, 64)
	if err1 != nil || err2 != nil {
		return cached == want
	}
	return ci >= wi
}

func keyPrefix(key string) string {
	for i := 0; i < len(key); i++ {
		if key[i] == ':' {
			return key[:i]
		}
	}
	return key
}
