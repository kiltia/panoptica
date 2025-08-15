package noop

import (
	"crawler/pkg/models"
	"net/url"
)

type NoopPageCache struct{}

func NewNoopPageCache() *NoopPageCache {
	return &NoopPageCache{}
}

func (nc *NoopPageCache) GetWebpage(
	url *url.URL,
	pageType string,
) (*models.CacheEntry[models.CachedWebpage], error) {
	return nil, nil
}

func (nc *NoopPageCache) UpsertWebpage(
	url *url.URL,
	data models.CachedWebpage,
) error {
	return nil
}

type NoopRobotsCache struct{}

func NewNoopRobotsCache() *NoopRobotsCache {
	return &NoopRobotsCache{}
}

func (nc *NoopRobotsCache) GetRobots(
	url *url.URL,
) (*models.CacheEntry[models.CachedRobots], error) {
	return nil, nil
}

func (nc *NoopRobotsCache) UpsertRobots(data models.CachedRobots) error {
	return nil
}
