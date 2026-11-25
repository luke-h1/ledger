package bootstrap

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	var lc net.ListenConfig
	lis, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := lis.Addr().String()
	require.NoError(t, lis.Close())
	return addr
}

func readyz(t *testing.T, check Check) (int, string) {
	t.Helper()
	addr := freeAddr(t)
	t.Setenv("HTTP_ADDR", addr)
	go Run(Options{Name: "t", Ready: []Check{check}})
	var code int
	var body string
	require.Eventually(t, func() bool {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+"/readyz", nil)
		if err != nil {
			return false
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return false
		}
		defer func() { _ = res.Body.Close() }()
		raw, _ := io.ReadAll(res.Body)
		code, body = res.StatusCode, string(raw)
		return true
	}, 5*time.Second, 20*time.Millisecond)
	return code, body
}

func TestReadyWhenChecksPass(t *testing.T) {
	code, body := readyz(t, func(context.Context) error { return nil })
	require.Equal(t, http.StatusOK, code)
	require.JSONEq(t, `{"status":"ready"}`, body)
}

func TestNotReadyWhenCheckFails(t *testing.T) {
	code, body := readyz(t, func(context.Context) error { return errors.New("db down") })
	require.Equal(t, http.StatusServiceUnavailable, code)
	require.JSONEq(t, `{"status":"unavailable"}`, body)
}
