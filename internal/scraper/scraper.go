// Package scraper contains internal structs and methods related to Scraper.
package scraper

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"

	"crawler/internal/scraper/config"
	"crawler/internal/scraper/parser"
	"crawler/pkg/cache"
	"crawler/pkg/cert"
	"crawler/pkg/dnscache"
	"crawler/pkg/scraper"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"resty.dev/v3"
)

type PageScraper interface {
	Do(
		ctx context.Context,
		url *url.URL,
		opts scraper.FetchOptions,
	) (scraper.FetcherResult, error)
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
	parser *parser.Parser,
	dnsCache dnscache.DNSCache,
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
	f.parser = parser

	if cfg.EnableHeadless {
		headless, err := NewHeadlessScraper(ctx, &cfg.Headless, headlessCache)
		if err != nil {
			return nil, err
		}
		go headless.Healthcheck(ctx)
		f.headless = headless
	}
	return &f, nil
}

func (f *Scraper) Fetch(
	ctx context.Context,
	url *url.URL,
	opts scraper.FetchOptions,
) (data scraper.FetcherResult, err error) {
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
	case scraper.HeadlessStrategyTrue:
		data, err = f.headless.Do(ctx, url, opts)
	case scraper.HeadlessStrategyFalse:
		data, err = f.simple.Do(ctx, url, opts)
	default:
		otelzap.Ctx(ctx).
			Warn("Unknown headless strategy, fallback to simple strategy")
		data, err = f.simple.Do(ctx, url, opts)
	}
	return data, err
}

func (s *Scraper) Parse(
	ctx context.Context,
	data scraper.FetcherResult,
	parser scraper.ContentParserType,
	parseMarkdown bool,
	parseEmails bool,
) (parsed scraper.ParserResult, err error) {
	return s.parser.FullParse(
		ctx,
		io.NopCloser(strings.NewReader(*data.Content)),
		data.Certificate,
		data.FinalURL,
		parser,
		parseMarkdown,
		parseEmails,
	)
}

func (s *Scraper) ParseTables(
	ctx context.Context,
	data scraper.FetcherResult,
	classNames []string,
	unwrapLinks bool,
) (parsed scraper.TableParseData, err error) {
	return s.parser.ParseTables(
		ctx,
		io.NopCloser(strings.NewReader(*data.Content)),
		classNames,
		unwrapLinks,
	)
}

// Frees all resources, closes remaining connections.
func (f *Scraper) Close() {
	if f.cfg.EnableHeadless {
		f.headless.Close()
	}
}

type ParserResult struct {
	HTMLData        scraper.HTMLData
	CertificateInfo *cert.CertificateInfo
}

type TableParseData struct {
	ParsedTables []scraper.ParsedTable
}

// Represents data that has been gathered as a result
// of the fetching process.
type FetcherResult struct {
	Cache          *cache.CacheEntry[cache.CachedWebpage]
	Content        *string `validate:"required"`
	StatusCode     int16   `validate:"required"`
	Certificate    []byte
	Redirects      []string    `validate:"required"`
	URL            string      `validate:"required"`
	ResponseSize   *int64      `validate:"required"`
	ResponseTime   *float64    `validate:"required"`
	Headers        http.Header `validate:"required"`
	HeadlessUsed   bool
	RequestHeaders http.Header `validate:"required"`
	Encoding       string      `validate:"required"`
	UserAgent      string      `validate:"required"`
}

func (fd *FetcherResult) CanBeParsed() bool {
	return fd.StatusCode != 0
}

func FetcherResultFromCached(
	cacheEntry *cache.CacheEntry[cache.CachedWebpage],
) FetcherResult {
	data := cacheEntry.Data
	c := string(data.Content)
	return FetcherResult{
		URL:            data.URL,
		Content:        &c,
		StatusCode:     data.StatusCode,
		Certificate:    data.Certificate,
		Redirects:      data.Redirects,
		ResponseSize:   data.ResponseSize,
		ResponseTime:   data.ResponseTime,
		Headers:        data.Headers,
		HeadlessUsed:   data.HeadlessUsed,
		RequestHeaders: data.RequestHeaders,
		Encoding:       data.Encoding,
		UserAgent:      data.UserAgent,
		Cache:          cacheEntry,
	}
}

func FetcherResultFromResponse(
	resp *resty.Response,
) FetcherResult {
	var certData []byte
	if resp.RawResponse.TLS != nil &&
		len(resp.RawResponse.TLS.PeerCertificates) > 0 {
		certData = resp.RawResponse.TLS.PeerCertificates[0].Raw
	}

	status := int16(resp.StatusCode())
	size := resp.Size()
	time := resp.Duration().Seconds()
	content := resp.String()

	return FetcherResult{
		Headers:        resp.Header(),
		StatusCode:     status,
		URL:            resp.Request.URL,
		ResponseSize:   &size,
		ResponseTime:   &time,
		Content:        &content,
		Certificate:    certData,
		RequestHeaders: resp.Request.Header,
		Encoding:       resp.Header().Get("Content-Encoding"),
		UserAgent:      resp.Header().Get("User-Agent"),
	}
}

func (fd FetcherResult) ToCached() cache.CachedWebpage {
	c := []byte(*fd.Content)
	return cache.CachedWebpage{
		URL:            fd.URL,
		Content:        c,
		StatusCode:     fd.StatusCode,
		Certificate:    fd.Certificate,
		Redirects:      fd.Redirects,
		ResponseSize:   fd.ResponseSize,
		ResponseTime:   fd.ResponseTime,
		Headers:        fd.Headers,
		HeadlessUsed:   fd.HeadlessUsed,
		RequestHeaders: fd.RequestHeaders,
		UserAgent:      fd.UserAgent,
		Encoding:       fd.Encoding,
	}
}
