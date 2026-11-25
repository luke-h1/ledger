package redisclient

import (
	"context"
	"net"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	dialTimeout  = time.Second
	ioTimeout    = 500 * time.Millisecond
	poolTimeout  = time.Second
	maxRetries   = 2
	minIdleConns = 2
)

func Open(addrs []string) redis.UniversalClient {
	if len(addrs) == 1 {
		return redis.NewClient(&redis.Options{
			Addr:                  addrs[0],
			ContextTimeoutEnabled: true,
			DialTimeout:           dialTimeout,
			ReadTimeout:           ioTimeout,
			WriteTimeout:          ioTimeout,
			PoolTimeout:           poolTimeout,
			MinIdleConns:          minIdleConns,
			MaxRetries:            maxRetries,
		})
	}

	seeds := append([]string(nil), addrs...)
	return redis.NewClusterClient(&redis.ClusterOptions{
		Addrs:                 addrs,
		ContextTimeoutEnabled: true,
		DialTimeout:           dialTimeout,
		ReadTimeout:           ioTimeout,
		WriteTimeout:          ioTimeout,
		PoolTimeout:           poolTimeout,
		MinIdleConns:          minIdleConns,
		MaxRetries:            maxRetries,
		Dialer: func(ctx context.Context, network, nodeAddr string) (net.Conn, error) {
			var dialer net.Dialer
			return dialer.DialContext(ctx, network, rewriteClusterAddr(seeds, nodeAddr))
		},
	})
}

func rewriteClusterAddr(seeds []string, addr string) string {
	if len(seeds) == 0 {
		return addr
	}
	seedHost, _, err := net.SplitHostPort(seeds[0])
	if err != nil || !loopback(seedHost) {
		return addr
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil || loopback(host) {
		return addr
	}
	return net.JoinHostPort("127.0.0.1", port)
}

func loopback(host string) bool {
	switch strings.ToLower(host) {
	case "localhost", "127.0.0.1", "::1":
		return true
	default:
		return false
	}
}

func Ping(client redis.UniversalClient) func(context.Context) error {
	return func(ctx context.Context) error {
		return client.Ping(ctx).Err()
	}
}
