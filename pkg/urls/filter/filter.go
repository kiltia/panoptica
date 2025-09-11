// Package urlfilter provides high-level API for filtering out URL API.
package urlfilter

import (
	"errors"
	"fmt"
	"net/url"

	"crawler/pkg/executor/debug"
	"crawler/pkg/headers"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"
	"crawler/pkg/util/functools"

	"github.com/bits-and-blooms/bloom/v3"
	"github.com/temoto/robotstxt"
)

type TraversedPages = map[urls.RawURL]scraper.ScrapeResponse

type BaseScraperFilter struct {
	bloomFilter    *bloom.BloomFilter
	robots         robotstxt.RobotsData
	strategy       scraper.HeadlessStrategy
	mainPageURL    *url.URL
	debugInfo      map[debug.DebugKey]any
	debugCollector DebugCollector
}

func NewBaseScraperFilter(
	robots robotstxt.RobotsData,
	strategy scraper.HeadlessStrategy,
	debugCollector DebugCollector,
) BaseScraperFilter {
	bloomFilter := bloom.NewWithEstimates(100000, 0.01)
	return BaseScraperFilter{
		bloomFilter:    bloomFilter,
		robots:         robots,
		strategy:       strategy,
		debugInfo:      make(map[debug.DebugKey]any),
		debugCollector: debugCollector,
	}
}

func (f *BaseScraperFilter) SetMainPageURL(mainPageURL *url.URL) {
	f.mainPageURL = mainPageURL
	f.bloomFilter.Add([]byte(mainPageURL.String()))
}

func (f *BaseScraperFilter) Add(urls []string) {
	for _, u := range urls {
		f.bloomFilter.Add([]byte(u))
	}
}

type FilterFunc = func(mainPage *url.URL, scraped urls.ScrapedURL) bool

func (f *BaseScraperFilter) Filter(
	depth int,
	candidates []urls.ScrapedURL,
	traversedPages TraversedPages,
) ([]urls.ScrapedURL, error) {
	filterFuncs := []FilterFunc{
		func(mainPage *url.URL, scraped urls.ScrapedURL) bool {
			ok := urls.IsUseful(scraped, *mainPage)
			if !ok {
				f.debugCollector.Add(depth, debug.KeyUseless, scraped)
			}
			return ok
		},
		func(mainPage *url.URL, scraped urls.ScrapedURL) bool {
			robotsOk, err := checkRobotsTxt(
				f.robots,
				scraped.ResolvedURL,
				f.strategy,
			)
			ok := robotsOk && err == nil
			if !ok {
				f.debugCollector.Add(depth, debug.KeyRobots, scraped)
			}
			return ok
		},
		func(mainPage *url.URL, scraped urls.ScrapedURL) bool {
			_, exists := traversedPages[scraped.ResolvedURL]
			if exists {
				f.debugCollector.Add(depth, debug.KeyTraversed, scraped)
			}
			return !exists
		},
		func(mainPage *url.URL, scraped urls.ScrapedURL) bool {
			_, err := urls.ParseRawURL(scraped.ResolvedURL)
			ok := err == nil && scraped.ResolvedURL != ""
			if !ok {
				f.debugCollector.Add(depth, debug.KeyNotParsed, scraped)
			}
			return ok
		},
		func(mainPage *url.URL, scraped urls.ScrapedURL) bool {
			present := f.bloomFilter.Test([]byte(scraped.ResolvedURL))
			if !present {
				f.debugCollector.Add(depth, debug.KeyHallucinated, scraped)
			}
			return present
		},
	}

	return f.filter(candidates, filterFuncs...)
}

func (f *BaseScraperFilter) filter(
	candidates []urls.ScrapedURL,
	filters ...FilterFunc,
) ([]urls.ScrapedURL, error) {
	if f.mainPageURL == nil {
		return nil, fmt.Errorf("main page URL is not set")
	}

	result := candidates
	for _, filter := range filters {
		result = functools.Filter(result, func(u urls.ScrapedURL) bool {
			return filter(f.mainPageURL, u)
		})
	}

	return result, nil
}

func checkRobotsTxt(
	robotsData robotstxt.RobotsData,
	requestURL string,
	headlessStrategy scraper.HeadlessStrategy,
) (bool, error) {
	var path string
	link, err := urls.ParseRawURL(requestURL)
	if err != nil {
		return false, err
	}
	path = link.Path
	simpleGroup := robotsData.FindGroup(headers.SimpleUserAgent)
	headlessGroup := robotsData.FindGroup(headers.HeadlessUserAgent)

	headlessAllowed := headlessGroup == nil || headlessGroup.Test(path)
	simpleAllowed := simpleGroup == nil || simpleGroup.Test(path)
	switch headlessStrategy {
	case scraper.HeadlessStrategySmart:
		return simpleAllowed && headlessAllowed, nil
	case scraper.HeadlessStrategyTrue:
		return headlessAllowed, nil
	case scraper.HeadlessStrategyFalse:
		return simpleAllowed, nil
	default:
		return false, errors.New("unexpected headless strategy")
	}
}
