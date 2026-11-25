//go:build integration

package redisclient

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClusterReachableFromHostThroughLoopbackSeeds(t *testing.T) {
	addrs := os.Getenv("REDIS_ADDR")
	require.NotEmpty(t, addrs, "REDIS_ADDR comes from .env; run through make test-integration")
	client := Open(strings.Split(addrs, ","))
	t.Cleanup(func() { _ = client.Close() })
	for i := range 100 {
		key := "redisclient-test:" + strconv.Itoa(i)
		require.NoError(t, client.Set(t.Context(), key, i, 0).Err())
		got, err := client.Get(t.Context(), key).Int()
		require.NoError(t, err)
		require.Equal(t, i, got)
		require.NoError(t, client.Del(t.Context(), key).Err())
	}
}
