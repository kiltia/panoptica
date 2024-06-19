package fetcher

import (
	"context"
	"math/rand/v2"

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
			logging.Log(
				"fatal",
				"Error in browser initialization",
				logging.LogObject{Event: "startup", Error: err},
			)
		}
	}
	return &f
}

type FetchOptions struct {
	Strat                 HeadlessStrategy
	HeadlessRandomPercent int
	ForceRefresh          bool
	Tag                   string
}

func (f *Fetcher) Fetch(
	url string,
	opts FetchOptions,
) (data FetchData, cached *cache.CacheResponse, err error) {
	switch opts.Strat {
	case HeadlessStrategyTrue:
		data, cached, err = f.headless.Do(url, opts.ForceRefresh, opts.Tag)
	case HeadlessStrategyFalse:
		data, cached, err = f.simple.Do(url, opts.ForceRefresh, opts.Tag)
	case HeadlessStrategyRandom:
		logObject := logging.LogObject{Event: "fetching"}
		if rand.IntN(100) >= opts.HeadlessRandomPercent {
			logging.Log(
				"debug",
				"Randomly drawn the headless client",
				logObject,
			)
			data, cached, err = f.headless.Do(url, opts.ForceRefresh, opts.Tag)
		} else {
			logging.Log("debug", "Randomly drawn the simple client", logObject)
			data, cached, err = f.simple.Do(url, opts.ForceRefresh, opts.Tag)
		}
	default: // TODO(evgenymng): smart strategy
		data, cached, err = f.simple.Do(url, opts.ForceRefresh, opts.Tag)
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
