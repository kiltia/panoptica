package fetcher

import (
	"context"

	"crawler/internal/config"

	"go.uber.org/zap"
)

// The [Fetcher] component of the Web Crawler.
//
// Its goal is to perform HTTP requests to remote websites
// and try to successfully retrieve pages' content.
type Fetcher struct {
	headless *HeadlessFetcher
	simple   *SimpleFetcher
}

// Creates new [Fetcher] instance.
func New(ctx context.Context) *Fetcher {
	f := Fetcher{}
	f.simple = NewSimpleFetcher(ctx)
	if config.AppConfig.Fetcher.EnableHeadless {
		var err error
		f.headless, err = NewHeadlessFetcher(ctx)
		if err != nil {
			zap.S().Fatalw("Error in browser initialization", "err", err)
		}
	}
	return &f
}

func (f *Fetcher) Fetch(url string, strat HeadlessStrategy) (data FetchData, err error) {
	switch strat {
	case HeadlessStrategyTrue:
		data, err = f.headless.Do(url)
	default: // TODO(evgenymng): other strats
		data, err = f.simple.Do(url)
	}
	return data, err
}

// Frees all resources, closes remaining connections.
func (f *Fetcher) Close() {
	if config.AppConfig.Fetcher.EnableHeadless {
		f.headless.Close()
	}
}
