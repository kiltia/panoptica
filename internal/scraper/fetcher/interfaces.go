package fetcher

import (
	"context"
	"net/url"

	"crawler/internal/mongodb"
	"crawler/internal/noop"
	"crawler/pkg/models"
	"crawler/pkg/robots"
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

var (
	_ PageCache = (*mongodb.MongoRepo)(nil)
	_ PageCache = (*noop.NoopPageCache)(nil)
)

type RobotsCache interface {
	UpsertRobots(data models.CachedRobots) error
	GetRobots(url *url.URL) (*models.CacheEntry[models.CachedRobots], error)
}

var _ RobotsCache = (*mongodb.MongoRepo)(nil)

type RobotsTxtChecker interface {
	CheckRobotsTxt(
		ctx context.Context,
		url *url.URL,
		header string,
	) (*robots.RobotsCheckResult, error)
}

var _ RobotsTxtChecker = (*robots.RobotsTxtChecker)(nil)
