package fetcher

import (
	"context"

	"crawler/internal/config"
	"crawler/internal/fetcher/cache"
	"crawler/internal/logging"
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
func New(ctx context.Context, cclient *cache.MongoClient) *Fetcher {
	f := Fetcher{}
	f.simple = NewSimpleFetcher(ctx, cclient)
	if config.AppConfig.Fetcher.EnableHeadless {
		var err error
		f.headless, err = NewHeadlessFetcher(ctx, cclient)
		if err != nil {
			logging.Logger.Fatalw("Error in browser initialization", "err", err)
		}
	}
	return &f
}

func (f *Fetcher) Fetch(
	url string,
	strat HeadlessStrategy,
	forceRefresh bool,
) (data FetchData, cached *cache.CacheResponse, err error) {
	switch strat {
	case HeadlessStrategyTrue:
		data, cached, err = f.headless.Do(url, forceRefresh)
	default: // TODO(evgenymng): other strats
		data, cached, err = f.simple.Do(url, forceRefresh)
	}
	return data, cached, err
}

// Frees all resources, closes remaining connections.
func (f *Fetcher) Close() {
	if config.AppConfig.Fetcher.EnableHeadless {
		f.headless.Close()
	}
	f.simple.Close()
}
