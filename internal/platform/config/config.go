package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

func String(key string) string {
	return must(required(key))
}

func Optional(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

func Int(key string) int {
	return must(parsed(key, strconv.Atoi))
}

func Bool(key string) bool {
	return must(parsed(key, strconv.ParseBool))
}

func Duration(key string) time.Duration {
	return must(parsed(key, time.ParseDuration))
}

func List(key string) []string {
	raw := Optional(key)
	out := make([]string, 0, strings.Count(raw, ",")+1)
	for part := range strings.SplitSeq(raw, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func required(key string) (string, error) {
	v := Optional(key)
	if v == "" {
		return "", fmt.Errorf("%s is not set", key)
	}
	return v, nil
}

func parsed[T any](key string, parse func(string) (T, error)) (T, error) {
	raw, err := required(key)
	if err != nil {
		var zero T
		return zero, err
	}
	v, err := parse(raw)
	if err != nil {
		return v, fmt.Errorf("%s=%q: %w", key, raw, err)
	}
	return v, nil
}

func must[T any](v T, err error) T {
	if err != nil {
		slog.Error("config", "err", err.Error())
		os.Exit(1)
	}
	return v
}
