package cache

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

var errFillBusy = errors.New("cache fill in progress")

var background sync.Map

type freshness int

const (
	absent freshness = iota
	hit
	stale
)

const backgroundRefreshTimeout = 5 * time.Second

type policy struct {
	fresh time.Duration
	stale time.Duration
}

func ServeStale[T any](ctx context.Context, kv KV, group *singleflight.Group, key string, ttl, staleFor time.Duration, load func(context.Context) (T, error)) (T, error) {
	pol := policy{fresh: ttl, stale: max(staleFor, 0)}
	val, state, err := lookup[T](ctx, kv, key)
	if err != nil {
		slog.WarnContext(ctx, "cache unavailable, reading source", "key", key, "err", err.Error())
		return load(ctx)
	}

	switch state {
	case hit:
		return val, nil
	case stale:
		refreshBackground(kv, group, key, pol, load)
		return val, nil
	default:
		return fill(ctx, kv, group, key, pol, load)
	}
}

func refreshBackground[T any](kv KV, group *singleflight.Group, key string, pol policy, load func(context.Context) (T, error)) {
	if _, loaded := background.LoadOrStore(key, struct{}{}); loaded {
		return
	}
	go func() {
		defer background.Delete(key)
		bg, cancel := context.WithTimeout(context.Background(), backgroundRefreshTimeout)
		defer cancel()
		if _, err := fill(bg, kv, group, key, pol, load); err != nil {
			slog.Warn("cache background refresh", "key", key, "err", err.Error())
		}
	}()
}

func fill[T any](ctx context.Context, kv KV, group *singleflight.Group, key string, pol policy, load func(context.Context) (T, error)) (T, error) {
	ctx = context.WithoutCancel(ctx)
	out, err, shared := group.Do(key, func() (any, error) {
		if env, ok, err := read[T](ctx, kv, key); err == nil && ok && env.classify(time.Now()) == hit {
			return env.V, nil
		}
		won, err := acquire(ctx, kv, key)
		if err == nil && !won {
			if val, state, err := lookup[T](ctx, kv, key); err == nil && state != absent {
				return val, nil
			}
			err = errFillBusy
		}
		if !won {
			slog.WarnContext(ctx, "cache fill lock unavailable, reading source", "key", key, "err", err.Error())
			return load(ctx)
		}
		defer releaseLock(ctx, kv, lockKey(key))
		loaded, err := load(ctx)
		if err != nil {
			return nil, err
		}
		if err := put(ctx, kv, key, loaded, pol, time.Now()); err != nil {
			slog.WarnContext(ctx, "cache write", "key", key, "err", err.Error())
		}
		return loaded, nil
	})
	return unwrap[T](key, out, err, shared)
}

func acquire(ctx context.Context, kv KV, key string) (bool, error) {
	lock := lockKey(key)
	won, err := kv.SetNX(ctx, lock, "1", lockTTL)
	if err != nil || won {
		return won, err
	}
	if ready, err := waitForFill(ctx, kv, key); err != nil || ready {
		return false, err
	}
	return kv.SetNX(ctx, lock, "1", lockTTL)
}

func waitForFill(ctx context.Context, kv KV, key string) (bool, error) {
	for attempt := range 4 {
		if err := wait(ctx, attempt, 15*time.Millisecond, 80*time.Millisecond); err != nil {
			return false, err
		}
		raw, ok, err := kv.Get(ctx, key)
		if err != nil {
			return false, err
		}
		if ok && raw != "" {
			return true, nil
		}
	}
	return false, nil
}

func put[T any](ctx context.Context, kv KV, key string, value T, pol policy, at time.Time) error {
	freshUntil := at.Add(pol.fresh + freshJitter(pol.fresh))
	return write(ctx, kv, key, envelope[T]{
		V:          value,
		FreshUntil: freshUntil.UnixMilli(),
		StaleUntil: freshUntil.Add(pol.stale).UnixMilli(),
	}, freshUntil.Sub(at)+pol.stale)
}

func freshJitter(fresh time.Duration) time.Duration {
	span := fresh / 10
	if span <= 0 {
		return 0
	}
	return time.Duration(rand.Int64N(int64(span) + 1))
}

func (e envelope[T]) classify(now time.Time) freshness {
	ms := now.UnixMilli()
	if ms < e.FreshUntil {
		return hit
	}
	if ms < e.StaleUntil {
		return stale
	}
	return absent
}

func wait(ctx context.Context, attempt int, base, ceiling time.Duration) error {
	t := time.NewTimer(rand.N(min(base<<attempt, ceiling)))
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func lookup[T any](ctx context.Context, kv KV, key string) (T, freshness, error) {
	env, ok, err := read[T](ctx, kv, key)
	if err != nil {
		lookups.WithLabelValues(keyPrefix(key), "error").Inc()
		return env.V, absent, err
	}
	state := absent
	if ok {
		state = env.classify(time.Now())
	}
	lookups.WithLabelValues(keyPrefix(key), state.label()).Inc()
	return env.V, state, nil
}
