package scraper

import (
	"context"
	"net/url"

	"crawler/internal/scraper/config"
	"crawler/internal/scraper/parser"
	"crawler/pkg/models"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type PageScraper interface {
	Do(
		ctx context.Context,
		url *url.URL,
		opts FetchOptions,
	) (models.FetcherResult, error)
	Close()
}

// Scraper object the core component of the Web Scraper.
//
// Its goal is to perform HTTP requests to remote websites
// and try to successfully retrieve pages' content.
type Scraper struct {
	headless PageScraper
	simple   PageScraper
	parser   *parser.Parser
	cfg      *config.Config
}

// NewScraper creates [Scraper] instance.
func NewScraper(
	ctx context.Context,
	cfg *config.Config,
	simpleCache PageCache,
	robotsCache RobotsCache,
	headlessCache PageCache,
) (*Scraper, error) {
	var err error
	f := Scraper{cfg: cfg}

	if f.simple, err = NewSimpleScraper(
		ctx,
		&cfg.Simple,
		simpleCache,
		robotsCache,
		cfg.EnableCache,
	); err != nil {
		return nil, err
	}

	if cfg.EnableHeadless {
		headless, err := NewHeadlessScraper(ctx, &cfg.Headless, headlessCache)
		if err != nil {
			return nil, err
		}
		go headless.Healthcheck(ctx)
		f.headless, f.parser = headless, parser.New()
	}
	return &f, nil
}

func (f *Scraper) Fetch(
	ctx context.Context,
	url *url.URL,
	opts FetchOptions,
) (data models.FetcherResult, err error) {
	tracer := otel.Tracer("scraper.fetcher")
	ctx, span := tracer.Start(ctx, "Fetcher.Fetch",
		trace.WithAttributes(
			attribute.String("url", url.String()),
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
		// attribute.Int("status_code", int(*data.StatusCode)),
		// attribute.String("final_url", data.Url),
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
func (f *Scraper) Close() {
	if f.cfg.EnableHeadless {
		f.headless.Close()
	}
}
