package fetcher

import (
	"context"
	"math/rand/v2"

	"crawler/internal/config"
	"crawler/internal/fetcher/cache"
	"crawler/internal/log"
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
	logObject := log.L{Event: log.LogEventStartup}

	var err error
	f := Fetcher{}
	f.simple, err = NewSimpleFetcher(ctx, cclient)
	if err != nil {
		logObject.Error = err
		log.S.Fatalw("Error in simple client initialization", logObject)
	}

	if config.AppConfig.Fetcher.EnableHeadless {
		f.headless, err = NewHeadlessFetcher(ctx, cclient)
		if err != nil {
			logObject.Error = err
			log.S.Fatalw("Error in browser initialization", logObject)
		}
	}
	return &f
}

func (f *Fetcher) Fetch(
	url string,
	opts FetchOptions,
) (data FetchData, cached *cache.CacheResponse, err error) {
	switch opts.Strat {
	case HeadlessStrategyTrue:
		data, cached, err = f.headless.Do(url, opts)
	case HeadlessStrategyFalse:
		data, cached, err = f.simple.Do(url, opts)
	case HeadlessStrategyRandom:
		logObject := log.L{Event: log.LogEventFetching, TraceId: opts.TraceId}
		if rand.IntN(100) >= opts.HeadlessRandomPercent {
			log.S.Debugw(
				"Randomly drawn the headless client",
				logObject,
			)
			data, cached, err = f.headless.Do(url, opts)
		} else {
			log.S.Debugw("Randomly drawn the simple client", logObject)
			data, cached, err = f.simple.Do(url, opts)
		}
	default: // TODO(evgenymng): smart strategy
		data, cached, err = f.simple.Do(url, opts)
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
