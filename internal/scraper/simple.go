package scraper

import (
	"context"
	"crypto/tls"
	stderrors "errors"
	"fmt"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"slices"
	"time"

	"crawler/internal/mongodb"
	"crawler/internal/scraper/config"
	"crawler/pkg/cache"
	"crawler/pkg/errors"
	"crawler/pkg/headers"
	"crawler/pkg/robots"
	"crawler/pkg/scraper"

	"crawler/pkg/urls"
	"crawler/pkg/util"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"golang.org/x/net/publicsuffix"
	"resty.dev/v3"
)

type SimpleFetcher struct {
	// External HTTP session is used to perform HTTP requests
	// to remote websites.
	httpClient *resty.Client

	// Fetcher's cache client.
	pageCache   PageCache
	robotsCache RobotsCache

	enableCache bool

	cfg *config.SimpleConfig

	validate *validator.Validate
}

func NewSimpleScraper(
	ctx context.Context,
	cfg *config.SimpleConfig,
	simpleRepo PageCache,
	robotsRepo RobotsCache,
	enableCache bool,
) (*SimpleFetcher, error) {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
			ClientSessionCache: tls.NewLRUClientSessionCache(800),
		},
		TLSHandshakeTimeout: 10 * time.Second,
		MaxIdleConnsPerHost: 5,
		IdleConnTimeout:     3 * time.Second,
	}

	// create a cookie jar
	options := cookiejar.Options{
		PublicSuffixList: publicsuffix.List,
	}
	jar, err := cookiejar.New(&options)
	if err != nil {
		return nil, fmt.Errorf("initializing cookie jar: %w", err)
	}

	// main HTTP client
	httpClient := resty.New().
		SetTimeout(cfg.Timeout).
		SetHeaders(headers.SimpleClientHeaders()).
		SetRetryCount(0).
		SetCookieJar(jar).
		SetDebug(false).
		SetLogger(zap.S())
	httpClient.SetTransport(transport)

	validator := validator.New()

	return &SimpleFetcher{
		pageCache:   simpleRepo,
		cfg:         cfg,
		httpClient:  httpClient,
		validate:    validator,
		robotsCache: robotsRepo,
		enableCache: enableCache,
	}, nil
}

func (f *SimpleFetcher) Close() {
}

func (f *SimpleFetcher) scrape(
	ctx context.Context,
	url *url.URL,
	opts scraper.FetchOptions,
	debugInfo map[string]any,
	tracer trace.Tracer,
) (scraper.FetcherResult, error) {
	var data scraper.FetcherResult
	checker := robots.New(
		opts.SkipRobotsCheck,
		f.enableCache,
		f.robotsCache,
		f.httpClient,
	)
	_, err := checker.CheckRobotsTxt(ctx, url, headers.SimpleUserAgent)
	if err != nil {
		if stderrors.Is(err, robots.ErrDisallowed) {
			return data, errors.New(
				errors.ErrorTypeContent,
				"disallowed by robots.txt",
				errors.WithErrorCode(errors.ErrorCodeDisallowed),
				errors.WithDebugInfo(debugInfo),
				errors.WithInner(err),
			)
		} else {
			otelzap.S().Ctx(ctx).Debugw(
				"Insignificant error in the robots.txt handling",
				"error", err,
			)
		}
	}

	httpClient := f.httpClient.
		SetRedirectPolicy(
			resty.RedirectPolicyFunc(
				func(req *http.Request, via []*http.Request) error {
					return http.ErrUseLastResponse
				},
			),
		)

	resp, err := func() (*resty.Response, error) {
		ctx, httpSpan := tracer.Start(ctx, "SimpleFetcher.httpRequest",
			trace.WithAttributes(
				attribute.String("url", url.String()),
			),
		)
		defer httpSpan.End()
		otelzap.S().
			Ctx(ctx).
			Debugw("Performing HTTP request", "url", url.String())
		resp, err := httpClient.
			R().
			SetContext(ctx).
			Get(url.String())
		if err != nil {
			httpSpan.RecordError(err)
			otelzap.S().Ctx(ctx).
				Errorw("Error while fetching website content", "error", err)
		}
		httpSpan.SetAttributes(
			attribute.Int("status_code", resp.StatusCode()),
			attribute.Int64("response_size", resp.Size()),
			attribute.Float64(
				"response_time_seconds",
				resp.Duration().Seconds(),
			),
		)
		return resp, err
	}()
	if err != nil {
		return data, err
	}

	data = scraper.FetcherResultFromResponse(resp)

	content, encoding, err := f.parseResponseBody(ctx, resp)
	if err != nil {
		otelzap.Ctx(ctx).Debug("Error while parsing website body")
		return data, err
	}
	data.Content, data.Encoding = &content, encoding

	return data, nil
}

func (f *SimpleFetcher) handleHTTPResponse(
	ctx context.Context,
	data scraper.FetcherResult,
	currentURL *url.URL,
	debugInfo map[string]any,
) (*url.URL, error) {
	statusCode := data.StatusCode
	switch {
	case statusCode >= 400:
		return nil, errors.New(
			errors.ErrorTypeBadStatusCode,
			fmt.Sprintf("HTTP error status code: %d", data.StatusCode),
			errors.WithErrorCode(errors.ErrorCodeBadStatus),
			errors.WithDebugInfo(debugInfo),
		)
	case statusCode >= 300 && statusCode < 400:
		location := data.Headers.Get("Location")
		if location == "" {
			return currentURL, nil
		}

		nextURL, err := urls.ParseRawURL(location)
		if err != nil {
			return nil, fmt.Errorf(
				"error retrieving redirect location from headers after GET: %w",
				err,
			)
		}
		otelzap.S().
			Ctx(ctx).
			Debugw("Got redirect", "from", currentURL, "to", nextURL)
		currentURL = nextURL

		if slices.Contains(redirectBlacklist, currentURL.Host) {
			err = errors.New(
				errors.ErrorTypeNetwork,
				"Redirect to blacklisted domain",
				errors.WithErrorCode(errors.ErrorCodeStatusForbidden),
				errors.WithDebugInfo(debugInfo),
			)
			otelzap.Ctx(ctx).
				Debug("Got redirect on domain from blacklist")
			return currentURL, err
		}

	}
	return currentURL, nil
}

func (f *SimpleFetcher) writeToCache(
	ctx context.Context,
	data scraper.FetcherResult,
	url *url.URL,
) error {
	tracer := otel.Tracer("scraper.fetcher")
	_, cacheWriteSpan := tracer.Start(
		ctx,
		"SimpleFetcher.cacheWrite",
		trace.WithAttributes(
			attribute.String("url", url.String()),
			attribute.Int("content_size", len(*data.Content)),
		),
	)
	defer cacheWriteSpan.End()
	if f.pageCache != nil {
		err := f.pageCache.UpsertWebpage(
			url,
			data.ToCached(),
		)
		if err != nil {
			cacheWriteSpan.RecordError(err)
			otelzap.S().Ctx(ctx).Warnw(
				"storing data in cache",
				"error", err,
			)
			return err
		}
	}
	return nil
}

func (f *SimpleFetcher) followRedirect(
	ctx context.Context,
	currentURL *url.URL,
	opts scraper.FetchOptions,
	debugInfo map[string]any,
	redirects []string,
) (scraper.FetcherResult, *url.URL, error) {
	tracer := otel.Tracer("scraper.fetcher")
	ctx, span := tracer.Start(ctx, "SimpleFetcher.followRedirect",
		trace.WithAttributes(
			attribute.String("url", currentURL.String()),
			attribute.Bool("force_refresh", opts.ForceRefresh),
			attribute.Bool("skip_robots_check", opts.SkipRobotsCheck),
		),
	)
	defer span.End()
	debugInfo["url"] = currentURL.String()

	var scraped scraper.FetcherResult
	if cached, ok := f.checkCache(ctx, currentURL, opts); ok {
		scraped = scraper.FetcherResultFromCached(cached)
	} else {
		var err error
		scraped, err = f.scrape(ctx, currentURL, opts, debugInfo, tracer)
		if err != nil {
			return scraped, nil, f.handleError(err, debugInfo)
		}

		scraped.Redirects = append(redirects, urls.Normalize(currentURL).String())
		scraped.UserAgent = headers.SimpleUserAgent
		scraped.RequestHeaders = f.httpClient.Header()
		_ = f.writeToCache(ctx, scraped, currentURL)
	}

	nextURL, err := f.handleHTTPResponse(ctx, scraped, currentURL, debugInfo)
	if err != nil {
		return scraped, nil, err
	}

	if err := f.validate.Struct(scraped); err != nil {
		return scraped, nextURL, errors.New(
			errors.ErrorTypeUnexpected,
			"validating struct",
			errors.WithInner(err),
		)
	}

	return scraped, nextURL, nil
}

// Do navigates to the specified URL, follow redirects,
// and get page's content, response status code, or error, if any.
func (f *SimpleFetcher) Do(
	ctx context.Context,
	originalURL *url.URL,
	opts scraper.FetchOptions,
) (
	scraper.FetcherResult,
	error,
) {
	type opResult struct {
		result scraper.FetcherResult
		err    error
	}
	var err error

	tracer := otel.Tracer("scraper.fetcher")
	ctx, span := tracer.Start(ctx, "SimpleFetcher.Do",
		trace.WithAttributes(
			attribute.String("url", originalURL.String()),
			attribute.Bool("force_refresh", opts.ForceRefresh),
			attribute.Bool("skip_robots_check", opts.SkipRobotsCheck),
		),
	)

	otelzap.S().Ctx(ctx).Debugw("Performing HTTP request", "url", originalURL)

	ctx, cancel := context.WithTimeout(ctx, f.cfg.Timeout)
	defer cancel()

	debugInfo := map[string]any{
		"from": "resty",
		"url":  originalURL,
	}

	resultCh := make(chan opResult)

	go func(url url.URL) {
		var data scraper.FetcherResult
		currentURL := url
		defer func() {
			if err != nil {
				span.RecordError(err)
			}
			span.SetAttributes(
				// attribute.Int("status_code", int(*data.StatusCode)),
				attribute.String("final_url", data.FinalURL),
				attribute.Bool("cache_hit", data.Cache != nil),
			)
			span.End()
		}()
		for range f.cfg.MaxRedirects {
			scraped, nextURL, err := f.followRedirect(
				ctx,
				&currentURL,
				opts,
				debugInfo,
				data.Redirects,
			)
			data = scraped
			if err != nil {
				resultCh <- opResult{err: err, result: data}
				return
			}
			if *nextURL == currentURL {
				resultCh <- opResult{result: data, err: nil}
				break
			}
			currentURL = *nextURL
		}
		resultCh <- opResult{result: data, err: errors.New(
			errors.ErrorTypeNetwork,
			"Too many redirects",
			errors.WithErrorCode(errors.ErrorCodeTooManyRedirects),
			errors.WithDebugInfo(debugInfo),
		)}
	}(*originalURL)

	select {
	case <-ctx.Done():
		return scraper.FetcherResult{}, errors.New(
			errors.ErrorTypeNetwork,
			"Simple fetcher timed out",
			errors.WithErrorCode(errors.ErrorCodeSimpleTimeout),
			errors.WithDebugInfo(debugInfo),
		)
	case result := <-resultCh:
		return result.result, result.err
	}
}

func (f *SimpleFetcher) parseResponseBody(
	ctx context.Context,
	resp *resty.Response,
) (string, string, error) {
	tracer := otel.Tracer("scraper.fetcher")
	_, span := tracer.Start(ctx, "SimpleFetcher.parseResponseBody",
		trace.WithAttributes(
			attribute.Int("body_size", len(resp.Bytes())),
		),
	)
	defer span.End()

	content, encoding, err := util.ToUtf8(resp.Header(), resp.Bytes())
	if err != nil {
		span.RecordError(err)
	} else {
		span.SetAttributes(
			attribute.String("encoding", encoding),
			attribute.Int("content_length", len(content)),
		)
	}
	return content, encoding, err
}

// This function tries to convert generic [error] to
// the corresponding [ScraperError] using error itself
// and optionally a context.
//
// If it fails to convert the error, it simply logs it
// and wraps it into unexpected error.
func (f *SimpleFetcher) handleError(
	err error,
	debugInfo map[string]any,
) *errors.CrawlerError {
	if cerr, ok := err.(*errors.CrawlerError); ok {
		return cerr
	}

	var dnsErr *net.DNSError
	var opErr *net.OpError
	var addrErr *net.AddrError
	var unknownNetErr *net.UnknownNetworkError
	var timeoutError *url.Error

	if stderrors.As(err, &dnsErr) {
		return errors.New(
			errors.ErrorTypeNetwork,
			"DNS resolution",
			errors.WithErrorCode(errors.ErrorCodeDNSNotFound),
			errors.WithDebugInfo(debugInfo),
			errors.WithInner(err),
		)
	} else if stderrors.As(err, &opErr) {
		opFields := debugInfo
		opFields["op"] = opErr.Op
		opFields["net"] = opErr.Net
		opFields["source"] = opErr.Source
		opFields["address"] = opErr.Addr
		return errors.New(
			errors.ErrorTypeNetwork,
			"Could not establish connection",
			errors.WithErrorCode(errors.ErrorCodeNetOpFailed),
			errors.WithDebugInfo(opFields),
			errors.WithInner(err),
		)
	} else if stderrors.As(err, &addrErr) {
		addrFields := debugInfo
		addrFields["address"] = addrErr.Addr
		return errors.New(
			errors.ErrorTypeNetwork,
			addrErr.Error(),
			errors.WithErrorCode(errors.ErrorCodeAddressError),
			errors.WithDebugInfo(addrFields),
			errors.WithInner(err),
		)
	} else if stderrors.As(err, &timeoutError) {
		return errors.New(
			errors.ErrorTypeNetwork,
			"TLS handshake timeout reached",
			errors.WithErrorCode(errors.ErrorCodeSimpleTimeout),
			errors.WithDebugInfo(debugInfo),
			errors.WithInner(err),
		)
	} else if stderrors.As(err, &unknownNetErr) {
		netFields := debugInfo
		netFields["network"] = unknownNetErr
		return errors.New(
			errors.ErrorTypeNetwork,
			err.Error(),
			errors.WithDebugInfo(netFields),
			errors.WithInner(err),
		)
	}

	strErr := err.Error()
	if strErr == "invalid byte in chunk length" {
		return errors.New(
			errors.ErrorTypeContent,
			"Invalid byte in chunk length",
			errors.WithErrorCode(errors.ErrorCodeInvalidByte),
			errors.WithDebugInfo(debugInfo),
			errors.WithInner(err),
		)
	}

	// No context available, use regular zap
	zap.S().Debug(
		"Unknown error in simple error handling routine",
	)
	return errors.New(
		errors.ErrorTypeUnexpected,
		err.Error(),
		errors.WithDebugInfo(debugInfo),
		errors.WithInner(err),
	)
}

func (f *SimpleFetcher) checkCache(
	ctx context.Context,
	url *url.URL,
	opts scraper.FetchOptions,
) (*cache.CacheEntry[cache.CachedWebpage], bool) {
	tracer := otel.Tracer("scraper.fetcher")
	ctx, span := tracer.Start(ctx, "SimpleFetcher.checkCache",
		trace.WithAttributes(
			attribute.String("url", url.String()),
		),
	)
	defer span.End()

	if opts.ForceRefresh || f.pageCache == nil {
		span.SetAttributes(attribute.Bool("cache_hit", false))
		return nil, false
	}

	cached, err := f.pageCache.GetWebpage(
		url,
		string(mongodb.CollectionFastRotateSimple),
	)
	if err != nil {
		span.RecordError(err)
		otelzap.S().Ctx(ctx).Warnw(
			"fetching data from cache",
			"error", err,
		)
		return nil, false
	}

	if cached != nil {
		span.SetAttributes(attribute.Bool("cache_hit", true))
		otelzap.Ctx(ctx).Debug("Using cached response")
	} else {
		span.SetAttributes(attribute.Bool("cache_hit", false))
	}

	return cached, cached != nil
}
