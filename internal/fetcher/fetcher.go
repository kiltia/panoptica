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
		f.discoverer, err = discoverer.NewFromFile(
			config.AppConfig.Discoverer.PathFeatureExtractorPath,
			config.AppConfig.Discoverer.TextFeatureExtractorPath,
			config.AppConfig.Discoverer.LogisticRegressionPath,
			config.AppConfig.Discoverer.LogregThreshold,
			config.AppConfig.Discoverer.UsefulLinkThreshold,
		)
		if err != nil {
			logObject.Error = err
			log.S.Fatalw("Error to initialize discoverer", logObject)
		}
		f.parser = parser.New()
	}
	return &f
}

func (f *Fetcher) Fetch(
	url string,
	opts FetchOptions,
) (data FetchData, err error) {
	logObject := log.L{Event: log.LogEventFetching, TraceId: opts.TraceId}

	switch opts.Strat {
	case HeadlessStrategyTrue:
		data, err = f.headless.Do(url, opts)

	case HeadlessStrategyFalse:
		data, err = f.simple.Do(url, opts)

	case HeadlessStrategyRandom:
		if rand.IntN(100) >= opts.HeadlessRandomPercent {
			log.S.Debugw(
				"Randomly drawn the headless client",
				logObject,
			)
			data, err = f.headless.Do(url, opts)
		} else {
			log.S.Debugw("Randomly drawn the simple client", logObject)
			data, err = f.simple.Do(url, opts)
		}

	case HeadlessStrategySmart:
		headlessNeed := false
		data, err = f.simple.Do(url, opts)
		if cerr, ok := err.(*errors.CrawlerError); ok {
			headlessNeed = cerr.NeedHeadless
		} else {
			urls, err := f.parser.ParseUrls(
				io.NopCloser(strings.NewReader(data.Content)),
				data.FinalUrl,
				opts.UrlParser,
			)
			if err != nil {
				return data, errors.NewContentDecodeError(map[string]any{})
			}
			headlessNeed, err = f.discoverer.IsHeadlessNeeded(urls, data.FinalUrl)
			if err != nil {
				return data, err
			}
		}
		if headlessNeed {
			log.S.Debugw("Need to use the headless client", logObject)
			data, err = f.headless.Do(url, opts)
		}

	default:
		data, err = f.simple.Do(url, opts)
	}
	return data, err
}

// Frees all resources, closes remaining connections.
func (f *Fetcher) Close() {
	if config.AppConfig.Fetcher.EnableHeadless {
		f.headless.Close()
	}
	f.simple.Close()
}
