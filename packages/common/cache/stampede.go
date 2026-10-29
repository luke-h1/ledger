package cache

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/luke-h1/ledger/packages/common/metrics"
	"golang.org/x/sync/singleflight"
)

var errFillBusy = errors.New("cache fill in progress")

var background sync.Map

// Freshness: Expiring is fresh but inside the refresh-ahead window; Stale is
// past the fresh TTL but inside the serve-stale window.
type Freshness int

const (
	Absent Freshness = iota
	Hit
	Expiring
	Stale
)

type policy struct {
	fresh   time.Duration
	refresh time.Duration
	stale   time.Duration
}

// RefreshAhead reloads in the background once less than refreshBefore of the
// TTL remains, so a herd never sees a miss.
func RefreshAhead[T any](ctx context.Context, kv KV, group *singleflight.Group, key string, ttl, refreshBefore time.Duration, minStamp string, load func(context.Context) (T, string, error)) (T, error) {
	if refreshBefore < 0 {
		refreshBefore = 0
	}

	if ttl > 0 && refreshBefore > ttl {
		refreshBefore = ttl
	}

	return readThrough(ctx, kv, group, key, policy{fresh: ttl, refresh: refreshBefore}, minStamp, load)
}

// ServeStale serves the old value for staleFor past the TTL while one
// background refresh runs. A stamp older than minStamp is never served.
func ServeStale[T any](ctx context.Context, kv KV, group *singleflight.Group, key string, ttl, staleFor time.Duration, minStamp string, load func(context.Context) (T, string, error)) (T, error) {
	if staleFor < 0 {
		staleFor = 0
	}
	return readThrough(ctx, kv, group, key, policy{fresh: ttl, stale: staleFor}, minStamp, load)
}

// A non-positive fresh TTL bypasses the cache.
func readThrough[T any](ctx context.Context, kv KV, group *singleflight.Group, key string, pol policy, minStamp string, load func(context.Context) (T, string, error)) (T, error) {
	var zero T
	if pol.fresh <= 0 {
		loaded, _, err := load(ctx)
		return loaded, err
	}

	val, state, err := Lookup[T](ctx, kv, key, minStamp)

	if err != nil {
		return zero, err
	}

	switch state {
	case Hit:
		return val, nil

	case Expiring, Stale:
		refreshBackground(kv, group, key, pol, minStamp, load)
		return val, nil

	default:
		return fill(ctx, kv, group, key, pol, minStamp, load)
	}
}

func refreshBackground[T any](kv KV, group *singleflight.Group, key string, pol policy, minStamp string, load func(context.Context) (T, string, error)) {
	token := key + "|" + minStamp
	if _, loaded := background.LoadOrStore(token, struct{}{}); loaded {
		return
	}
	go func() {
		defer background.Delete(token)
		bg, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = fill(bg, kv, group, key, pol, minStamp, load)
	}()
}

// fill dedupes in-process with singleflight and across processes with a Redis
// lock. A lock loser waits for the winner's value, retries the lock once, then
// returns errFillBusy.
func fill[T any](ctx context.Context, kv KV, group *singleflight.Group, key string, pol policy, minStamp string, load func(context.Context) (T, string, error)) (T, error) {
	out, err, shared := group.Do(key+"|"+minStamp, func() (any, error) {
		if val, state, err := Lookup[T](ctx, kv, key, minStamp); err != nil {
			return nil, err
		} else if state == Hit {
			return val, nil
		}
		lockKey := "lock:" + key
		won, err := kv.SetNX(ctx, lockKey, "1", 5*time.Second)
		if err != nil {
			return nil, err
		}
		if !won {
			val, ready, err := waitForValue[T](ctx, kv, key, minStamp)
			if err != nil {
				return nil, err
			}
			if ready {
				return val, nil
			}
			won, err = kv.SetNX(ctx, lockKey, "1", 5*time.Second)
			if err != nil {
				return nil, err
			}
			if !won {
				return nil, errFillBusy
			}
		}
		defer func() { _ = kv.Del(context.WithoutCancel(ctx), lockKey) }()
		loaded, stamp, err := load(ctx)
		if err != nil {
			return nil, err
		}
		if err := put(ctx, kv, key, loaded, stamp, pol, timeNow()); err != nil {
			return nil, err
		}
		return loaded, nil
	})
	return unwrap[T](key, out, err, shared)
}

// waitForValue accepts an expiring or stale value, not only a Hit.
func waitForValue[T any](ctx context.Context, kv KV, key, minStamp string) (T, bool, error) {
	var zero T
	for attempt := 0; attempt < 4; attempt++ {
		if err := wait(ctx, attempt, 15*time.Millisecond, 80*time.Millisecond); err != nil {
			return zero, false, err
		}
		val, state, err := Lookup[T](ctx, kv, key, minStamp)
		if err != nil {
			return zero, false, err
		}
		if state != Absent {
			return val, true, nil
		}
	}
	return zero, false, nil
}

func put[T any](ctx context.Context, kv KV, key string, value T, stamp string, pol policy, at time.Time) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	freshUntil := at.Add(pol.fresh)
	refreshAt := freshUntil.Add(-pol.refresh)
	staleUntil := freshUntil.Add(pol.stale)
	body, err := json.Marshal(envelope{
		V:          raw,
		S:          stamp,
		RefreshAt:  refreshAt.UnixMilli(),
		FreshUntil: freshUntil.UnixMilli(),
		StaleUntil: staleUntil.UnixMilli(),
	})
	if err != nil {
		return err
	}
	keep := pol.fresh + pol.stale
	return kv.Set(ctx, key, string(body), keep+jitter(keep))
}

// A zero FreshUntil comes from Aside, which sets no windows.
func classify(env envelope, now time.Time) Freshness {
	if env.FreshUntil == 0 {
		return Hit
	}
	ms := now.UnixMilli()
	if ms < env.FreshUntil {
		if env.RefreshAt > 0 && ms >= env.RefreshAt {
			return Expiring
		}
		return Hit
	}
	if env.StaleUntil > env.FreshUntil && ms < env.StaleUntil {
		return Stale
	}
	return Absent
}

// wait uses full jitter: a random sleep below min(base<<attempt, max).
func wait(ctx context.Context, attempt int, base, max time.Duration) error {
	ceiling := min(base<<attempt, max)
	t := time.NewTimer(rand.N(ceiling))
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func unwrap[T any](key string, out any, err error, shared bool) (T, error) {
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

// Lookup treats a missing key, an undecodable entry, or a stamp older than
// minStamp as Absent.
func Lookup[T any](ctx context.Context, kv KV, key, minStamp string) (T, Freshness, error) {
	var zero T
	raw, ok, err := kv.Get(ctx, key)
	if err != nil || !ok {
		return zero, Absent, err
	}
	var env envelope
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		return zero, Absent, nil
	}
	if !stampFresh(env.S, minStamp) {
		return zero, Absent, nil
	}
	var decoded T
	if err := json.Unmarshal(env.V, &decoded); err != nil {
		return zero, Absent, nil
	}
	return decoded, classify(env, timeNow()), nil
}
