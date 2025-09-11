// Package robots provides high-level API for working with robots.txt
// within the project.
//
// The primary thing here is RobotsTxtChecker, which is responsible for
// robots.txt related logic.
// It also utilizes RobotsCache interface and can retrieve cached robots.txt
// from the cache.
package robots

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"crawler/pkg/cache"

	"github.com/temoto/robotstxt"
	"resty.dev/v3"
)

type RobotsCheckResult struct {
	Data      *robotstxt.RobotsData
	RobotsURL *url.URL
	Content   string
}

type RobotsCache interface {
	UpsertRobots(data cache.CachedRobots) error
	GetRobots(url *url.URL) (*cache.CacheEntry[cache.CachedRobots], error)
}

type RobotsTxtChecker struct {
	skipCheck   bool
	enableCache bool
	httpClient  *resty.Client
	cache       RobotsCache
}

func New(
	skipCheck bool,
	enableCache bool,
	cache RobotsCache,
	httpClient *resty.Client,
) *RobotsTxtChecker {
	return &RobotsTxtChecker{
		skipCheck:  skipCheck,
		cache:      cache,
		httpClient: httpClient,
	}
}

var (
	ErrDisallowed          = errors.New("url is disallowed by robots.txt")
	ErrCacheIsNotAvailable = errors.New("cache is not available")
)

func (c *RobotsTxtChecker) tryCache(
	url *url.URL,
) (*cache.CachedRobots, error) {
	if !c.enableCache {
		return nil, ErrCacheIsNotAvailable
	}
	cached, err := c.cache.GetRobots(url)
	if err != nil {
		return nil, err
	}
	if cached != nil {
		return &cached.Data, nil
	}
	return nil, nil
}

// CheckRobotsTxt checks robots.txt for the given [url] and [header].
//
// NOTE(evgenymng, nrydanov): this entire logic should (probably?) be moved to
// the executor.
//
// This function tries to find out, if the crawler is banned
// from accessing the [url].
//
// HTTP response codes are interpreted according to Google's spec.
// For more info, see the implementation of [robotstxt.FromStatusAndBytes].
//
// Server-side errors are interpreted as a "no". In case of unexpected
// error, returns one.
func (c *RobotsTxtChecker) CheckRobotsTxt(
	ctx context.Context,
	url *url.URL,
	header string,
) (*RobotsCheckResult, error) {
	var result RobotsCheckResult
	if c.skipCheck {
		return &result, nil
	}

	robotsURL := *url

	result.RobotsURL = &robotsURL
	result.RobotsURL.Path = "/robots.txt"

	cached, err := c.tryCache(result.RobotsURL)
	if err == nil {
		result.Content = cached.Content
		result.Data, err = robotstxt.FromString(cached.Content)
		if err != nil {
			return nil, fmt.Errorf("parsing cached robots.txt: %w", err)
		}
	} else {
		var resp *resty.Response
		resp, err = c.httpClient.R().SetContext(ctx).Get(result.RobotsURL.String())
		if err != nil {
			return nil, fmt.Errorf(
				"error fetching robots.txt from website: %w",
				err,
			)
		}

		robotsBytes := resp.Bytes()
		result.Content = string(robotsBytes)
		result.Data, err = robotstxt.FromStatusAndBytes(
			resp.StatusCode(),
			robotsBytes,
		)
		if err != nil {
			return &result, fmt.Errorf("parsing robots.txt: %w", err)
		}
	}

	if grp := result.Data.FindGroup(header); grp != nil && !grp.Test(url.Path) {
		return &result, ErrDisallowed
	}
	return &result, nil
}
