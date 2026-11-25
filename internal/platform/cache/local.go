package cache

import (
	"context"
	"sync"
	"time"
)

type localEntry struct {
	value   string
	expires time.Time
}

type Local struct {
	next    KV
	ttl     time.Duration
	max     int
	mu      sync.Mutex
	entries map[string]localEntry
}

func NewLocal(next KV, ttl time.Duration, maxEntries int) *Local {
	return &Local{next: next, ttl: ttl, max: max(maxEntries, 1), entries: make(map[string]localEntry)}
}

func (l *Local) Get(ctx context.Context, key string) (string, bool, error) {
	now := time.Now()
	l.mu.Lock()
	entry, ok := l.entries[key]
	l.mu.Unlock()
	if ok && now.Before(entry.expires) {
		lookups.WithLabelValues(keyPrefix(key), "local").Inc()
		return entry.value, true, nil
	}
	value, found, err := l.next.Get(ctx, key)
	if err != nil || !found {
		return value, found, err
	}
	l.store(key, value, now)
	return value, true, nil
}

func (l *Local) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	if err := l.next.Set(ctx, key, value, ttl); err != nil {
		l.forget(key)
		return err
	}
	l.store(key, value, time.Now())
	return nil
}

func (l *Local) SetNX(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	return l.next.SetNX(ctx, key, value, ttl)
}

func (l *Local) Del(ctx context.Context, keys ...string) error {
	for _, key := range keys {
		l.forget(key)
	}
	return l.next.Del(ctx, keys...)
}

func (l *Local) store(key, value string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.entries[key]; !ok && len(l.entries) >= l.max {
		l.evict(now)
	}
	l.entries[key] = localEntry{value: value, expires: now.Add(l.ttl)}
}

func (l *Local) evict(now time.Time) {
	for key, entry := range l.entries {
		if !now.Before(entry.expires) {
			delete(l.entries, key)
		}
	}
	for key := range l.entries {
		if len(l.entries) < l.max {
			return
		}
		delete(l.entries, key)
	}
}

func (l *Local) forget(key string) {
	l.mu.Lock()
	delete(l.entries, key)
	l.mu.Unlock()
}
