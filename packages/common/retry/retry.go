package retry

import (
	"context"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
)

// sleeps for a full-jitter backoff: a uniform draw from [0, min(max, base<<attempt)).
func Wait(ctx context.Context, attempt int, base, max time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	delay := fullJitter(attempt, base, max)
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func fullJitter(attempt int, base, max time.Duration) time.Duration {
	if base <= 0 {
		base = time.Millisecond
	}

	if max < base {
		max = base
	}

	delay := base

	for i := 0; i < attempt; i++ {
		if delay >= max/2 {
			delay = max
			break
		}
		delay *= 2
	}

	if delay > max {
		delay = max
	}

	if delay <= 0 {
		return 0
	}

	return time.Duration(rand.Int64N(int64(delay)))
}

// Do calls fn until it returns nil, the context ends, or attempts run out.
func Do(ctx context.Context, attempts int, base, max time.Duration, fn func() error) error {
	if attempts < 1 {
		attempts = 1
	}
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		if err = fn(); err == nil {
			return nil
		}
		if attempt == attempts-1 {
			return err
		}
		if waitErr := Wait(ctx, attempt, base, max); waitErr != nil {
			return waitErr
		}
	}
	return err
}

// DoHTTP repeats a request when the failure is transient.
// GET, HEAD, PUT, and DELETE are retried. POST and PATCH are retried only
// when the request carries Idempotency-Key
func DoHTTP(ctx context.Context, client *http.Client, req *http.Request) (*http.Response, error) {
	if client == nil {
		client = http.DefaultClient
	}

	attempts := 1

	if replayable(req) {
		attempts = 3
	}

	var lastErr error

	for attempt := 0; attempt < attempts; attempt++ {
		next := req.Clone(ctx)
		res, err := client.Do(next)
		if err != nil {
			lastErr = err
			if attempt == attempts-1 {
				return nil, err
			}
			if waitErr := Wait(ctx, attempt, 25*time.Millisecond, 400*time.Millisecond); waitErr != nil {
				return nil, waitErr
			}
			continue
		}

		if !retryStatus(res.StatusCode) || attempt == attempts-1 {
			return res, nil
		}
		wait := retryAfter(res)
		_, _ = io.Copy(io.Discard, res.Body)
		res.Body.Close()
		var waitErr error
		if wait > 0 {
			waitErr = Wait(ctx, 0, wait, wait)
		} else {
			waitErr = Wait(ctx, attempt, 25*time.Millisecond, 400*time.Millisecond)
		}
		if waitErr != nil {
			return nil, waitErr
		}
	}
	return nil, lastErr

}

func replayable(req *http.Request) bool {
	switch req.Method {
	case http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete, http.MethodOptions:
		return true
	}
	return req.Header.Get("Idempotency-Key") != "" && req.GetBody != nil
}

func retryStatus(code int) bool {
	switch code {
	case http.StatusRequestTimeout, http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return code >= 500
	}
}

func retryAfter(res *http.Response) time.Duration {
	raw := res.Header.Get("Retry-After")
	if raw == "" {
		return 0
	}
	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds <= 0 || seconds > 2 {
		return 0
	}
	return time.Duration(seconds) * time.Second
}
