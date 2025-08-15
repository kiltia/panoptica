package fetcher

import (
	"context"
	"crawler/internal/mongodb"
	"crawler/internal/noop"
	"crawler/pkg/models"
	"crawler/pkg/robots"
	"net/url"
)

type PageCache interface {
	GetWebpage(
		url *url.URL,
		pageType string,
	) (*models.CacheEntry[models.CachedWebpage], error)
	UpsertWebpage(
		url *url.URL,
		data models.CachedWebpage,
	) error
}

var _ PageCache = (*mongodb.MongoCache)(nil)
var _ PageCache = (*noop.NoopPageCache)(nil)

type RobotsCache interface {
	UpsertRobots(data models.CachedRobots) error
	GetRobots(url *url.URL) (*models.CacheEntry[models.CachedRobots], error)
}

var _ RobotsCache = (*mongodb.MongoCache)(nil)

type RobotsTxtChecker interface {
	CheckRobotsTxt(ctx context.Context, url *url.URL, header string) (*robots.RobotsCheckResult, error)
}

var _ RobotsTxtChecker = (*robots.RobotsTxtChecker)(nil)
