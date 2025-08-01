package dnscache

import (
	"context"
	"fmt"
	"net"
	"time"

	"crawler/pkg/util/functools"

	"github.com/redis/go-redis/v9"
)

const RedisPrefix = "crawling:dnscache"

const EmptyMarker = "__EMPTY__"

type RedisCache struct {
	client *redis.Client
	Logger Logger
}

func NewRedisCache(client *redis.Client) *RedisCache {
	c := &RedisCache{
		client: client,
	}
	return c
}

func (r RedisCache) Get(ctx context.Context, host string) ([]net.IP, bool) {
	host = fmt.Sprintf("%s:%s", RedisPrefix, host)
	val, err := r.client.LRange(ctx, host, 0, -1).Result()
	if err != nil {
		r.Logger.Debugf("dns cache error for %s: %s", host, err)
		return nil, false
	}

	if len(val) == 1 && val[0] == EmptyMarker {
		r.Logger.Debugf("empty dns cache record for %s", host)
		return []net.IP{}, true
	}

	if len(val) == 0 {
		r.Logger.Debugf("dns cache miss for %s", host)
		return nil, false
	}

	ips := make([]net.IP, len(val))
	for i, v := range val {
		ip := net.ParseIP(v)
		if ip == nil {
			r.Logger.Debugf("dns cache invalid IP for %s: %s", host, v)
			return nil, false
		}
		ips[i] = ip
	}

	r.Logger.Debugf("dns cache hit for %s: %s", host, ips)

	// TODO: check if the IPs are valid
	return ips, true
}

func (r RedisCache) Set(
	ctx context.Context,
	host string,
	ips []net.IP,
	ttl time.Duration,
) {
	host = fmt.Sprintf("%s:%s", RedisPrefix, host)

	values := functools.Map(ips, func(ip net.IP) any {
		return ip.String()
	})
	r.Logger.Debugf("dns cache set for %s: %s", host, values)

	if len(values) == 0 {
		r.Logger.Debugf("attempt to set empty DNS cache for %s", host)
		values = []any{EmptyMarker}
	}

	r.client.LPush(ctx, host, values...)
	r.client.Expire(ctx, host, ttl)
}
