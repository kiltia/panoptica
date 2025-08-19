// Package urlfilter provides high-level API for filtering out URL API.
package urlfilter

import (
	"errors"
	"fmt"
	"net/url"

	"crawler/pkg/headers"
	"crawler/pkg/models"
	"crawler/pkg/urls"
	"crawler/pkg/util/functools"

	"github.com/bits-and-blooms/bloom/v3"
	"github.com/temoto/robotstxt"
)

type TraversedPages = map[urls.RawURL]models.ScrapeResponse

type BaseScraperFilter struct {
	bloomFilter    *bloom.BloomFilter
	robots         *robotstxt.RobotsData
	strategy       models.HeadlessStrategy
	mainPageURL    *url.URL
	debugCollector DebugCollector
}

func NewBaseScraperFilter(
	robots *robotstxt.RobotsData,
	strategy models.HeadlessStrategy,
	debugCollector DebugCollector,
) *BaseScraperFilter {
	bloomFilter := bloom.NewWithEstimates(100000, 0.01)
	return &BaseScraperFilter{
		bloomFilter:    bloomFilter,
		robots:         robots,
		strategy:       strategy,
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
			f.debugCollector.AddFilteredAsUseless(depth, scraped)
			return urls.IsUseful(scraped, *mainPage)
		},
		func(mainPage *url.URL, scraped urls.ScrapedURL) bool {
			f.debugCollector.AddFilteredByRobots(depth, scraped)
			robotsOk, err := checkRobotsTxt(
				*f.robots,
				scraped.ResolvedURL,
				f.strategy,
			)
			return robotsOk && err == nil
		},
		func(mainPage *url.URL, scraped urls.ScrapedURL) bool {
			f.debugCollector.AddFilteredAsTraversed(depth, scraped)
			_, exists := traversedPages[scraped.ResolvedURL]
			return !exists
		},
		func(mainPage *url.URL, scraped urls.ScrapedURL) bool {
			f.debugCollector.AddFilteredAsNotParsed(depth, scraped)
			_, err := urls.ParseRawURL(scraped.ResolvedURL)
			ok := err == nil && scraped.ResolvedURL != ""
			return ok
		},
		func(mainPage *url.URL, scraped urls.ScrapedURL) bool {
			f.debugCollector.AddHallucinated(depth, scraped.ResolvedURL)
			return !f.bloomFilter.Test([]byte(scraped.ResolvedURL))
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

	var result []urls.ScrapedURL
	for _, filter := range filters {
		result = functools.Filter(candidates, func(u urls.ScrapedURL) bool {
			return filter(f.mainPageURL, u)
		})
	}

	return result, nil
}

func checkRobotsTxt(
	robotsData robotstxt.RobotsData,
	requestURL string,
	headlessStrategy models.HeadlessStrategy,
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
	case models.HeadlessStrategySmart:
		return simpleAllowed && headlessAllowed, nil
	case models.HeadlessStrategyTrue:
		return headlessAllowed, nil
	case models.HeadlessStrategyFalse:
		return simpleAllowed, nil
	default:
		return false, errors.New("unexpected headless strategy")
	}
}
