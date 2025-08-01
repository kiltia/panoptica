package fetcher

import (
	"context"

	"crawler/internal/cache"
	"crawler/internal/scraper/config"
	"crawler/pkg/dnscache"
	"crawler/pkg/models"
	"crawler/pkg/urls"

	"go.uber.org/zap"
)

// The [Fetcher] component of the Web Scraper.
//
// Its goal is to perform HTTP requests to remote websites
// and try to successfully retrieve pages' content.
type Fetcher struct {
	headless *HeadlessFetcher
	simple   *SimpleFetcher
	cfg      *config.Config
}

// Creates new [Fetcher] instance.
func NewFetcher(
	ctx context.Context,
	cfg *config.Config,
	cclient *cache.MongoClient,
	dnsCache dnscache.DNSCache,
) (*Fetcher, error) {
	var err error
	f := Fetcher{}
	f.simple, err = NewSimpleFetcher(ctx, &cfg.Simple, cclient, dnsCache)
	if err != nil {
		return nil, err
	}

	if cfg.EnableHeadless {
		f.headless, err = NewHeadlessFetcher(ctx, &cfg.Headless, cclient)
		if err != nil {
			return nil, err
		}
		go f.headless.Healthcheck(ctx)
	}
	return &f, nil
}

func (f *Fetcher) Fetch(
	ctx context.Context,
	url urls.RawURL,
	opts FetchOptions,
) (data models.FetcherResult, err error) {
	switch opts.Strat {
	case models.HeadlessStrategyTrue:
		data, err = f.headless.Do(ctx, url, opts)
	case models.HeadlessStrategyFalse:
		data, err = f.simple.Do(ctx, url, opts)
	default:
		zap.S().Warn("Unknown headless strategy, fallback to simple strategy")
		data, err = f.simple.Do(ctx, url, opts)
	}
	return data, err
}

// Frees all resources, closes remaining connections.
func (f *Fetcher) Close() {
	if f.cfg.EnableHeadless {
		f.headless.Close()
	}
}
