package eventprocessing

import (
	"fmt"
	"net/url"

	"crawler/pkg/models"
	"crawler/pkg/urls"
	"crawler/pkg/util/functools"

	"github.com/bits-and-blooms/bloom/v3"
	"github.com/temoto/robotstxt"
	"go.uber.org/zap"
)

type BaseScraperFilter struct {
	bloomFilter *bloom.BloomFilter
	robots      *robotstxt.RobotsData
	strategy    models.HeadlessStrategy
	logger      *zap.SugaredLogger
	mainPageURL *url.URL
}

func NewBaseScraperFilter(
	robots *robotstxt.RobotsData,
	strategy models.HeadlessStrategy,
	logger *zap.SugaredLogger,
) *BaseScraperFilter {
	bloomFilter := bloom.NewWithEstimates(100000, 0.01)
	return &BaseScraperFilter{
		bloomFilter: bloomFilter,
		robots:      robots,
		strategy:    strategy,
		logger:      logger,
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

func (f *BaseScraperFilter) Filter(
	debugStep *models.DebugStep,
	candidates []urls.ScrapedURL,
	traversedPages TraversedPages,
) ([]urls.ScrapedURL, error) {
	if f.mainPageURL == nil {
		return nil, fmt.Errorf("main page URL is not set")
	}
	// NOTE(nrydanov): It is okay to perform this check even if we passed
	// parse_rebots_txt=false, because robots is empty in this case.
	filteredUrls := functools.Filter(
		candidates,
		func(cand urls.ScrapedURL) bool {
			finalURL := cand.FinalURL()
			// NOTE(nrydanov): This removing bad extensions, links outside the domain
			// and other stuff
			{
				useful := urls.IsUseful(cand, *f.mainPageURL)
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
					*f.robots,
					cand.FinalURL(),
					f.strategy,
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
				_, exists := traversedPages[cand.FinalURL()]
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
				present := f.bloomFilter.Test([]byte(cand.FinalURL()))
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

	return filteredUrls, nil
}
