package redisclient

import (
	"context"
	"net"
	"strings"

	"github.com/redis/go-redis/v9"
)

func Open(addr string) redis.UniversalClient {
	addrs := splitAddrs(addr)

	// single node redis
	if len(addrs) == 0 {
		addrs = []string{"localhost:6379"}
	}

	if len(addrs) == 1 {
		return redis.NewClient(&redis.Options{Addr: addrs[0]})
	}
	seeds := append([]string(nil), addrs...)

	return redis.NewClusterClient(&redis.ClusterOptions{
		Addrs: addrs,
		Dialer: func(ctx context.Context, network, nodeAddr string) (net.Conn, error) {
			var dialer net.Dialer
			return dialer.DialContext(ctx, network, rewriteClusterAddr(seeds, nodeAddr))
		},
	})
}

func splitAddrs(addr string) []string {
	parts := strings.Split(addr, ",")
	addrs := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			addrs = append(addrs, part)
		}
	}
	return addrs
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
	for _, seed := range seeds {
		_, seedPort, err := net.SplitHostPort(seed)
		if err == nil && seedPort == port {
			return net.JoinHostPort("127.0.0.1", port)
		}
	}
	return addr
}

func loopback(host string) bool {
	switch strings.ToLower(host) {
	case "localhost", "127.0.0.1", "::1":
		return true
	default:
		return false
	}
}
