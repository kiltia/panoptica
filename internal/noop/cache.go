// Package noop contains logic related to "no-op" implementations of
// external interfaces. Primarily, it is used to disable some features
// by request.
package noop

import (
	"net/url"

	"crawler/internal/cache"
)

type NoopPageCache struct{}

func NewNoopPageCache() *NoopPageCache {
	return &NoopPageCache{}
}

func (nc *NoopPageCache) GetWebpage(
	url *url.URL,
	pageType string,
) (*cache.CacheEntry[cache.CachedWebpage], error) {
	return nil, nil
}

func (nc *NoopPageCache) UpsertWebpage(
	url *url.URL,
	data cache.CachedWebpage,
) error {
	return nil
}

type NoopRobotsCache struct{}

func NewNoopRobotsCache() *NoopRobotsCache {
	return &NoopRobotsCache{}
}

func (nc *NoopRobotsCache) GetRobots(
	url *url.URL,
) (*cache.CacheEntry[cache.CachedRobots], error) {
	return nil, nil
}

func (nc *NoopRobotsCache) UpsertRobots(data cache.CachedRobots) error {
	return nil
}
