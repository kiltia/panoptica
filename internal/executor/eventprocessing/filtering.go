package eventprocessing

import (
	"net/url"

	"crawler/pkg/models"
	"crawler/pkg/urls"
	"crawler/pkg/util/functools"

	"github.com/bits-and-blooms/bloom/v3"
	"github.com/temoto/robotstxt"
	"go.uber.org/zap"
)

type ScraperFilter struct {
	bloomFilter    *bloom.BloomFilter
	robots         *robotstxt.RobotsData
	strategy       models.HeadlessStrategy
	logger         *zap.SugaredLogger
	traversedPages TraversedPages
	mainPageURL    *url.URL
}

func NewScraperFilter(
	robots *robotstxt.RobotsData,
	strategy models.HeadlessStrategy,
	logger *zap.SugaredLogger,
	traversedPages TraversedPages,
	mainPageURL *url.URL,
) *ScraperFilter {
	bloomFilter := bloom.NewWithEstimates(100000, 0.01)
	bloomFilter.Add([]byte(mainPageURL.String()))
	return &ScraperFilter{
		bloomFilter:    bloomFilter,
		robots:         robots,
		strategy:       strategy,
		logger:         logger,
		traversedPages: traversedPages,
		mainPageURL:    mainPageURL,
	}
}

func (sf *ScraperFilter) Add(urls []urls.ScrapedURL) {
	for _, url := range urls {
		sf.bloomFilter.Add([]byte(url.FinalURL()))
	}
}

func (sf *ScraperFilter) Filter(
	debugStep *models.DebugStep,
	candidates []urls.ScrapedURL,
) []urls.ScrapedURL {
	// NOTE(nrydanov): It is okay to perform this check even if we passed
	// parse_rebots_txt=false, because robots is empty in this case.
	filteredUrls := functools.Filter(
		candidates,
		func(cand urls.ScrapedURL) bool {
			finalURL := cand.FinalURL()
			// NOTE(nrydanov): This removing bad extensions, links outside the domain
			// and other stuff
			{
				useful := urls.IsUseful(cand, *sf.mainPageURL)
				if !useful {
					debugStep.FilteredAsUseless = append(
						debugStep.FilteredAsUseless,
						finalURL,
					)
					return false
				}
			}
			// NOTE(nrydanov): Robots.txt check
			{
				robotsOk, err := checkRobotsTxt(
					sf.logger,
					*sf.robots,
					cand.FinalURL(),
					sf.strategy,
				)
				robotsOk = robotsOk && err == nil
				if !robotsOk {
					debugStep.FilteredByRobots = append(
						debugStep.FilteredByRobots,
						cand.FinalURL(),
					)
					return false
				}
			}
			// NOTE(nrydanov): Remove already processed URLs
			{
				_, exists := sf.traversedPages[cand.FinalURL()]
				if exists {
					debugStep.FilteredAsTraversed = append(
						debugStep.FilteredAsTraversed,
						cand.FinalURL(),
					)
					return false
				}
			}
			// NOTE(nrydanov): Filter out URLs that can't be parsed and empty URLS
			{
				_, err := urls.ParseRawURL(finalURL)
				ok := err == nil && finalURL != ""
				if !ok {
					debugStep.FilteredAsNotParsed = append(
						debugStep.FilteredAsNotParsed,
						finalURL,
					)
					return false
				}
			}

			// NOTE(nrydanov): 	Filter out URLs that are not in the available URLs
			{
				present := sf.bloomFilter.Test([]byte(cand.FinalURL()))
				if !present {
					debugStep.Hallucinated = append(
						debugStep.Hallucinated,
						cand.FinalURL(),
					)
					return false
				}
			}
			return true
		},
	)

	return filteredUrls
}
