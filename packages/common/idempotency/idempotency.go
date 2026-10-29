package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

var (
	ErrNotFound     = errors.New("idempotency key not found")
	ErrHashMismatch = errors.New("idempotency key reused with a different request")
)

type Record struct {
	Key         string
	RequestHash string
	StatusCode  int
	Response    json.RawMessage
	ExpiresAt   time.Time
}

// Replayed is true when the response comes from a stored record.
type Result struct {
	Status   int
	Response json.RawMessage
	Replayed bool
}

type Store interface {
	Get(ctx context.Context, key string) (Record, error)
	Insert(ctx context.Context, rec Record) error
}

// seperate parts so that ("ab", "c") and ("a", "bc") differ.
func Hash(parts ...[]byte) string {
	h := sha256.New()

	for _, p := range parts {
		_, _ = h.Write(p)
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Execute runs `fn` once per key and replays its response until ttl expires.
// A failed `fn` stores nothing, so the client can retry with the same key.
// Two concurrent calls with one key both run fn; the first Insert wins.
func Execute(ctx context.Context, store Store, key, hash string, ttl time.Duration, fn func() (int, []byte, error)) (Result, error) {
	if key == "" {
		return Result{}, errors.New("missing idempotency key")
	}

	if rec, err := store.Get(ctx, key); err == nil {
		if rec.ExpiresAt.After(time.Now()) {
			if rec.RequestHash != hash {
				return Result{}, ErrHashMismatch
			}
			return Result{Status: rec.StatusCode, Response: rec.Response, Replayed: true}, nil
		}
	} else if !errors.Is(err, ErrNotFound) {
		return Result{}, err
	}

	status, body, err := fn()

	if err != nil {
		return Result{}, err
	}

	rec := Record{
		Key:         key,
		RequestHash: hash,
		StatusCode:  status,
		Response:    body,
		ExpiresAt:   time.Now().Add(ttl),
	}

	if err := store.Insert(ctx, rec); err != nil {
		existing, getErr := store.Get(ctx, key)
		if getErr != nil {
			return Result{}, err
		}

		if existing.RequestHash != hash {
			return Result{}, ErrHashMismatch
		}

		return Result{Status: existing.StatusCode, Response: existing.Response, Replayed: true}, nil
	}
	return Result{Status: status, Response: body}, nil
}
