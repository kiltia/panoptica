package dnscache

import (
	"context"
	"net"
	"time"
)

type NoopCache struct{}

func (n *NoopCache) Get(context.Context, string) ([]net.IP, bool) {
	return []net.IP{}, false
}

func (n *NoopCache) Set(context.Context, string, []net.IP, time.Duration) {
}
