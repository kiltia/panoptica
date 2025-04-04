package fetcher

import (
	"context"

	"crawler/internal/scraper/config"
	"crawler/internal/scraper/fetcher/cache"
	"crawler/internal/scraper/parser"
	"crawler/pkg/log"
)

// The [Fetcher] component of the Web Crawler.
//
// Its goal is to perform HTTP requests to remote websites
// and try to successfully retrieve pages' content.
type Fetcher struct {
	headless *HeadlessFetcher
	simple   *SimpleFetcher
	parser   *parser.Parser
}

// Creates new [Fetcher] instance.
func New(ctx context.Context, cclient *cache.MongoClient) *Fetcher {
	var err error
	f := Fetcher{}
	f.simple, err = NewSimpleFetcher(ctx, cclient)
	if err != nil {
		log.S.Fatal("Error in simple client initialization")
	}

	if config.C.Fetcher.EnableHeadless {
		f.headless, err = NewHeadlessFetcher(ctx, cclient)
		if err != nil {
			log.S.Fatal("Error in browser initialization")
		}
		f.parser = parser.New()
	}
	return &f
}

func (f *Fetcher) Fetch(
	ctx context.Context,
	url string,
	opts FetchOptions,
) (data FetchData, err error) {
	switch opts.Strat {
	case HeadlessStrategyTrue:
		data, err = f.headless.Do(ctx, url, opts)

	case HeadlessStrategyFalse:
		data, err = f.simple.Do(ctx, url, opts)

	default:
		log.S.Warn("Unknown headless strategy, fallback to simple strategy")
		data, err = f.simple.Do(ctx, url, opts)
	}
	return data, err
}

// Frees all resources, closes remaining connections.
func (f *Fetcher) Close() {
	if config.C.Fetcher.EnableHeadless {
		f.headless.Close()
	}
}
