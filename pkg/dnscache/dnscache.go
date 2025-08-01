package dnscache

import (
	"context"
	"net"
	"time"
)

type DNSCacheName string

type DNSCache interface {
	Get(ctx context.Context, key string) ([]net.IP, bool)
	Set(ctx context.Context, key string, ips []net.IP, ttl time.Duration)
}

var (
	_ DNSCache = &NoopCache{}
	_ DNSCache = &InMemoryCache{}
	_ DNSCache = &RedisCache{}
)

const (
	DNSCacheNameRedis    DNSCacheName = "redis"
	DNSCacheNameInMemory DNSCacheName = "inmemory"
	DNSCacheNameNoop     DNSCacheName = "noop"
)
