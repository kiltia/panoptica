package fetcher

import (
	"context"
	"io"
	"math/rand/v2"
	"strings"

	"crawler/internal/config"
	"crawler/internal/discoverer"
	"crawler/internal/errors"
	"crawler/internal/fetcher/cache"
	"crawler/internal/log"
	"crawler/internal/parser"
)

// The [Fetcher] component of the Web Crawler.
//
// Its goal is to perform HTTP requests to remote websites
// and try to successfully retrieve pages' content.
type Fetcher struct {
	headless   *HeadlessFetcher
	simple     *SimpleFetcher
	discoverer *discoverer.Discoverer
	parser     *parser.Parser
}

// Creates new [Fetcher] instance.
func New(ctx context.Context, cclient *cache.MongoClient) *Fetcher {
	l := log.L().Tag(log.TagStartup)

	var err error
	f := Fetcher{}
	f.simple, err = NewSimpleFetcher(ctx, cclient)
	if err != nil {
		log.S.Fatal("Error in simple client initialization", l.Error(err))
	}

	if config.C.Fetcher.EnableHeadless {
		f.headless, err = NewHeadlessFetcher(ctx, cclient)
		if err != nil {
			log.S.Fatal("Error in browser initialization", l.Error(err))
		}
		f.discoverer, err = discoverer.NewFromFile(
			config.C.Discoverer.PathFeatureExtractorPath,
			config.C.Discoverer.TextFeatureExtractorPath,
			config.C.Discoverer.LogisticRegressionPath,
			config.C.Discoverer.LogregThreshold,
			config.C.Discoverer.UsefulLinkThreshold,
		)
		if err != nil {
			log.S.Fatal("Error to initialize discoverer", l.Error(err))
		}
		f.parser = parser.New()
	}
	return &f
}

func (f *Fetcher) Fetch(
	ctx context.Context,
	url string,
	opts FetchOptions,
	l log.LogObject,
) (data FetchData, err error) {
	l = l.Tag(log.TagFetching)

	switch opts.Strat {
	case HeadlessStrategyTrue:
		data, err = f.headless.Do(ctx, url, opts)

	case HeadlessStrategyFalse:
		data, err = f.simple.Do(ctx, url, opts)

	case HeadlessStrategyRandom:
		if rand.IntN(100) >= opts.HeadlessRandomPercent {
			log.S.Debug("Randomly drawn the headless client", l)
			data, err = f.headless.Do(ctx, url, opts)
		} else {
			log.S.Debug("Randomly drawn the simple client", l)
			data, err = f.simple.Do(ctx, url, opts)
		}

	case HeadlessStrategySmart:
		headlessNeed := false
		data, err = f.simple.Do(ctx, url, opts)
		if cerr, ok := err.(*errors.CrawlerError); ok {
			headlessNeed = cerr.NeedHeadless
		} else {
			urls, err := f.parser.ParseUrls(
				io.NopCloser(strings.NewReader(data.Content)),
				data.Url,
				opts.UrlParser,
			)
			if err != nil {
				return data, errors.NewContentDecodeError(map[string]any{})
			}
			headlessNeed, err = f.discoverer.IsHeadlessNeeded(urls, data.Url)
			if err != nil {
				return data, err
			}
		}
		if headlessNeed {
			log.S.Debug("Need to use the headless client", l)
			data, err = f.headless.Do(ctx, url, opts)
		}

	default:
		log.S.Warn("Unknown headless strategy, fallback to simple strategy", l)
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
