package fetcher

import (
	"context"

	"crawler/internal/cache"
	"crawler/internal/scraper/config"
	"crawler/internal/scraper/parser"
	"crawler/pkg/models"
	"crawler/pkg/urls"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// The [Fetcher] component of the Web Scraper.
//
// Its goal is to perform HTTP requests to remote websites
// and try to successfully retrieve pages' content.
type Fetcher struct {
	headless *HeadlessFetcher
	simple   *SimpleFetcher
	parser   *parser.Parser
	cfg      *config.Config
}

// Creates new [Fetcher] instance.
func NewFetcher(
	ctx context.Context,
	cfg *config.Config,
	cclient *cache.MongoClient,
) (*Fetcher, error) {
	var err error
	f := Fetcher{cfg: cfg}
	f.simple, err = NewSimpleFetcher(ctx, &cfg.Simple, cclient)
	if err != nil {
		return nil, err
	}

	if cfg.EnableHeadless {
		f.headless, err = NewHeadlessFetcher(ctx, &cfg.Headless, cclient)
		go f.headless.Healthcheck(ctx)
		if err != nil {
			return nil, err
		}
		go f.headless.Healthcheck(ctx)
		f.parser = parser.New()
	}
	return &f, nil
}

func (f *Fetcher) Fetch(
	ctx context.Context,
	url urls.RawURL,
	opts FetchOptions,
) (data models.FetcherResult, err error) {
	tracer := otel.Tracer("scraper.fetcher")
	ctx, span := tracer.Start(ctx, "Fetcher.Fetch",
		trace.WithAttributes(
			attribute.String("url", url),
			attribute.String("strategy", string(opts.Strat)),
			attribute.Bool("force_refresh", opts.ForceRefresh),
			attribute.Bool("skip_robots_check", opts.SkipRobotsCheck),
		),
	)
	defer func() {
		if err != nil {
			span.RecordError(err)
		}
		span.SetAttributes(
			attribute.Int("status_code", int(data.StatusCode)),
			attribute.String("final_url", data.Url),
		)
		span.End()
	}()

	switch opts.Strat {
	case models.HeadlessStrategyTrue:
		data, err = f.headless.Do(ctx, url, opts)
	case models.HeadlessStrategyFalse:
		data, err = f.simple.Do(ctx, url, opts)
	default:
		otelzap.Ctx(ctx).
			Warn("Unknown headless strategy, fallback to simple strategy")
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
