package dnscache

import (
	"context"
	"net"
	"sync"
	"time"
)

type Logger interface {
	Debugf(format string, args ...any)
}

type cacheItem struct {
	ips       []net.IP
	expiresAt time.Time
}

type InMemoryCache struct {
	mu     *sync.Mutex
	m      map[string]cacheItem
	Logger Logger
	closed chan struct{}
}

func NewInMemoryCache() *InMemoryCache {
	c := &InMemoryCache{
		m:  make(map[string]cacheItem),
		mu: &sync.Mutex{},
	}
	go c.cleanUp()
	return c
}

func (c *InMemoryCache) Close() {
	close(c.closed)
}

func (c *InMemoryCache) cleanUp() {
	ticker := time.NewTicker(time.Minute)
	for {
		select {
		case <-c.closed:
			return
		case <-ticker.C:
			c.mu.Lock()
			for k, v := range c.m {
				if time.Now().After(v.expiresAt) {
					delete(c.m, k)
				}
			}
			c.mu.Unlock()
		}
	}
}

func (c *InMemoryCache) Get(_ context.Context, key string) ([]net.IP, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	val, ok := c.m[key]
	if ok {
		c.Logger.Debugf("dns cache hit for: %s, ips: %s", key, val.ips)
	}
	return val.ips, ok
}

func (c *InMemoryCache) Set(
	ctx context.Context,
	key string,
	ips []net.IP,
	ttl time.Duration,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Logger.Debugf("dns cache set for %s: %s", key, ips)
	c.m[key] = cacheItem{
		ips:       ips,
		expiresAt: time.Now().Add(ttl),
	}
}
