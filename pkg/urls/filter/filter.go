// Package urlfilter provides high-level API for filtering out URL API.
package urlfilter

import (
	"fmt"
	"net/url"

	"crawler/pkg/executor/debug"
	"crawler/pkg/headers"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"
	"crawler/pkg/util/functools"

	"github.com/bits-and-blooms/bloom/v3"
	"github.com/temoto/robotstxt"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

type TraversedPages = map[urls.RawURL]scraper.ScrapeResponse

type BaseScraperFilter struct {
	bloomFilter    *bloom.BloomFilter
	robots         robotstxt.RobotsData
	strategy       scraper.ScrapingMode
	mainPageURL    *url.URL
	debugInfo      map[debug.DebugKey]any
	debugCollector DebugCollector
}

func NewBaseScraperFilter(
	robots robotstxt.RobotsData,
	strategy scraper.ScrapingMode,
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
		func(mainPage *url.URL, u urls.ScrapedURL) bool {
			ok := urls.IsUseful(u, *mainPage)
			if !ok {
				otelzap.S().Debugw("URL is useless", "url", u.Resolved)
				f.debugCollector.Add(depth, debug.KeyUseless, u)
			}
			return ok
		},
		func(mainPage *url.URL, u urls.ScrapedURL) bool {
			robotsOk, err := checkRobotsTxt(
				f.robots,
				u.Resolved,
				f.strategy,
			)
			ok := robotsOk && err == nil
			if !ok {
				otelzap.S().
					Debugw("URL is robot", "url", u.Resolved, "err", err)
				f.debugCollector.Add(depth, debug.KeyRobots, u)
			}
			return ok
		},
		func(mainPage *url.URL, u urls.ScrapedURL) bool {
			_, exists := traversedPages[u.Resolved]
			if exists {
				otelzap.S().Debugw("URL is traversed", "url", u.Resolved)
				f.debugCollector.Add(depth, debug.KeyTraversed, u)
			}
			return !exists
		},
		func(mainPage *url.URL, u urls.ScrapedURL) bool {
			_, err := urls.ParseRawURL(u.Resolved)
			ok := err == nil && u.Resolved != ""
			if !ok {
				otelzap.S().Debugw("Unable to parse", "url", u.Resolved)
				f.debugCollector.Add(depth, debug.KeyNotParsed, u)
			}
			return ok
		},
		func(mainPage *url.URL, u urls.ScrapedURL) bool {
			present := f.bloomFilter.Test([]byte(u.Resolved))
			if !present {
				otelzap.S().Debugw("URL is hallucinated", "url", u.Resolved)
				f.debugCollector.Add(depth, debug.KeyHallucinated, u)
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
	headlessStrategy scraper.ScrapingMode,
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
	case scraper.SmartMode:
		return simpleAllowed && headlessAllowed, nil
	case scraper.HeadlessMode:
		return headlessAllowed, nil
	case scraper.SimpleMode:
		return simpleAllowed, nil
	default:
		panic(fmt.Errorf("unexpected headless strategy: %d", headlessStrategy))
	}
}
