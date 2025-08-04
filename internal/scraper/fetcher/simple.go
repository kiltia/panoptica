package fetcher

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

	"crawler/internal/cache"
	"crawler/internal/scraper/config"
	"crawler/pkg/errors"
	"crawler/pkg/headers"
	"crawler/pkg/models"

	"crawler/pkg/urls"
	"crawler/pkg/util"

	"github.com/go-resty/resty/v2"
	"github.com/temoto/robotstxt"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"golang.org/x/net/publicsuffix"
)

type SimpleFetcher struct {
	// External HTTP session is used to perform HTTP requests
	// to remote websites.
	httpClient *resty.Client

	// Fetcher's cache client.
	cclient *cache.MongoClient

	cfg *config.SimpleConfig
}

func NewSimpleFetcher(
	ctx context.Context,
	cfg *config.SimpleConfig,
	cclient *cache.MongoClient,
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
		SetRedirectPolicy(resty.RedirectPolicyFunc(func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		})).
		SetCookieJar(jar).
		SetDebug(false).
		SetLogger(zap.S())
	httpClient.SetTransport(transport)

	return &SimpleFetcher{
		cclient:    cclient,
		cfg:        cfg,
		httpClient: httpClient,
	}, nil
}

// NOTE(evgenymng, nrydanov): this entire logic should (probably?) be moved to
// the executor.
//
// This function tries to find out, if the crawler is banned
// from accessing the [url].
//
// HTTP response codes are interpreted according to Google's spec.
// For more info, see the implementation of [robotstxt.FromStatusAndBytes].
//
// Server-side errors are interpreted as a "no". In case of unexpected
// error, returns one.
func (f *SimpleFetcher) handleRobotsTxt(
	ctx context.Context,
	currUrl url.URL,
	debugInfo map[string]any,
) (*string, bool, error) {
	tracer := otel.Tracer("scraper.fetcher")
	ctx, span := tracer.Start(ctx, "SimpleFetcher.handleRobotsTxt",
		trace.WithAttributes(
			attribute.String("robots_url", currUrl.Host+"/robots.txt"),
		),
	)
	defer span.End()

	robotsUrl := currUrl
	robotsUrl.Path = "/robots.txt"
	robotsUrlStr := robotsUrl.String()

	var cached *models.CacheEntry[models.CachedRobots]
	var err error
	if f.cclient != nil {
		cached, err = f.cclient.GetRobots(robotsUrlStr)
		if err != nil {
			otelzap.S().Ctx(ctx).Warnw("Fetching data from cache", "error", err)
		}
	}

	var content string
	var robots *robotstxt.RobotsData

	if cached != nil { // try to parse from cache first
		span.SetAttributes(attribute.Bool("cache_hit", true))
		content = cached.Data.Content
		robots, err = robotstxt.FromString(content)
		if err != nil {
			span.RecordError(err)
			return nil, false, fmt.Errorf("parsing cached robots.txt: %w", err)
		}
		otelzap.Ctx(ctx).Debug("Using cached robots.txt")
	}

	if cached == nil { // fetch from the web
		span.SetAttributes(attribute.Bool("cache_hit", false))
		otelzap.Ctx(ctx).Debug("Fetching robots.txt from website")
		resp, err := f.httpClient.R().SetContext(ctx).Get(robotsUrlStr)
		if err != nil {
			span.RecordError(err)
			return nil, true, fmt.Errorf(
				"error fetching robots.txt from website: %w",
				err,
			)
		}
		span.SetAttributes(
			attribute.Int("response_size", len(resp.Body())),
			attribute.Int("status_code", resp.StatusCode()),
		)

		robotsBytes := resp.Body()
		content = string(robotsBytes)
		robots, err = robotstxt.FromStatusAndBytes(
			resp.StatusCode(),
			robotsBytes,
		)
		if err != nil {
			span.RecordError(err)
			return &content, true, errors.New(
				errors.ErrorTypeContent,
				"parsing robots.txt",
				errors.WithErrorCode(errors.ErrorCodeRobotsTxtParseError),
				errors.WithDebugInfo(debugInfo),
				errors.WithInner(err),
			)
		}

		if f.cclient != nil {
			data := models.CachedRobots{
				Url:     robotsUrlStr,
				Content: content,
			}
			if err = f.cclient.UpsertRobots(data); err != nil {
				otelzap.S().Ctx(ctx).
					Warnw("Caching robots.txt", "error", err)
			}
		}
	}

	// check if request is allowed by robots.txt
	grp := robots.FindGroup(headers.SimpleUserAgent)
	if grp == nil {
		return &content, true, nil
	}
	if !grp.Test(currUrl.Path) {
		return &content, false, errors.New(
			errors.ErrorTypeContent,
			"Request disallowed by robots.txt",
			errors.WithErrorCode(errors.ErrorCodeDisallowed),
			errors.WithDebugInfo(debugInfo),
		)
	}

	return &content, true, nil
}

// Navigate to the specified URL, follow redirects,
// and get page's content, response status code, or error, if any.
func (f *SimpleFetcher) Do(
	ctx context.Context,
	origUrl urls.RawURL,
	opts FetchOptions,
) (
	data models.FetcherResult,
	err error,
) {
	tracer := otel.Tracer("scraper.fetcher")
	ctx, span := tracer.Start(ctx, "SimpleFetcher.Do",
		trace.WithAttributes(
			attribute.String("url", origUrl),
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
			attribute.Bool("cache_hit", data.Cache != nil),
		)
		span.End()
	}()

	data.UserAgent = headers.SimpleUserAgent
	debugInfo := map[string]any{
		"from": "resty",
		"url":  origUrl,
	}

	prevUrl := &url.URL{}
	currUrl, err := url.Parse(origUrl)
	if err != nil {
		return data, err
	}

	okCh := make(chan bool, 1)
	errCh := make(chan error, 1)

	go func() {
		defer close(okCh)
		defer close(errCh)
		for range f.cfg.MaxRedirects {
			currUrl = prevUrl.ResolveReference(currUrl)
			currUrlStr := currUrl.String()
			debugInfo["url"] = currUrlStr

			cached, _ := f.checkCache(ctx, currUrlStr, opts)
			if cached != nil {
				data = models.FetcherResultFromCached(cached.Data)
				data.Cache = cached
			}

			if cached == nil {
				data.RequestHeaders = f.httpClient.Header
				if !opts.SkipRobotsCheck {
					otelzap.Ctx(ctx).Debug("Performing robots.txt check")
					robotsTxt, allowed, err := f.handleRobotsTxt(
						ctx, *currUrl, debugInfo,
					)
					data.RobotsTxt = robotsTxt

					if !allowed {
						otelzap.Ctx(ctx).Debug("robots.txt check disallowed")
						errCh <- err
						return
					}

					if err != nil {
						otelzap.S().Ctx(ctx).Debugw(
							"Minor error in the robots.txt handling. "+
								"Recovered successfully",
							"error", err,
						)
					}
				}

				_, httpSpan := tracer.Start(ctx, "SimpleFetcher.httpRequest",
					trace.WithAttributes(
						attribute.String("url", currUrlStr),
					),
				)
				otelzap.Ctx(ctx).Debug("Performing HTTP request")
				resp, err := f.httpClient.
					R().
					SetContext(ctx).
					Get(currUrlStr)
				if err != nil {
					httpSpan.RecordError(err)
					httpSpan.End()
					otelzap.Ctx(ctx).
						Debug("Error while fetching website content")
					errCh <- err
					return
				}
				data.Headers = resp.Header()
				data.StatusCode = int16(resp.StatusCode())
				data.Url = resp.Request.URL
				data.ResponseSize = resp.Size()
				data.ResponseTime = resp.Time().Seconds()
				httpSpan.SetAttributes(
					attribute.Int("status_code", resp.StatusCode()),
					attribute.Int64("response_size", resp.Size()),
					attribute.Float64(
						"response_time_seconds",
						resp.Time().Seconds(),
					),
				)
				httpSpan.End()

				if resp.RawResponse.TLS != nil &&
					len(resp.RawResponse.TLS.PeerCertificates) > 0 {
					data.Certificate = resp.RawResponse.TLS.PeerCertificates[0].Raw
				}

				content, encoding, err := f.parseResponseBody(ctx, resp)
				if err != nil {
					otelzap.Ctx(ctx).Debug("Error while parsing website body")
					errCh <- err
					return
				}
				data.Content = content
				data.Encoding = encoding

				if f.cclient != nil {
					_, cacheWriteSpan := tracer.Start(
						ctx,
						"SimpleFetcher.cacheWrite",
						trace.WithAttributes(
							attribute.String("url", currUrlStr),
							attribute.Int("content_size", len(data.Content)),
						),
					)
					err = f.cclient.UpsertWebpage(
						currUrlStr,
						data.ToCached(),
						cache.CollectionFastRotateSimple,
					)
					if err != nil {
						cacheWriteSpan.RecordError(err)
						otelzap.S().Ctx(ctx).Warnw(
							"Storing data in cache",
							"error", err,
						)
					}
					cacheWriteSpan.End()
				}
			}

			data.Redirects = append(data.Redirects, currUrlStr)
			switch {
			case data.StatusCode >= 400:
				errCh <- errors.New(
					errors.ErrorTypeBadStatusCode,
					fmt.Sprintf("HTTP error status code: %d", data.StatusCode),
					errors.WithErrorCode(errors.ErrorCodeBadStatus),
					errors.WithDebugInfo(debugInfo),
				)
				return
			case data.StatusCode >= 300 && data.StatusCode < 400:
				prevUrl = currUrl
				currUrl, err = urls.ParseRawURL(data.Headers.Get("Location"))
				if err != nil {
					errCh <- fmt.Errorf("error retrieving redirect location from headers after GET: %w", err)
					return
				}

				if slices.Contains(redirectBlacklist, currUrl.Host) {
					err = errors.New(
						errors.ErrorTypeNetwork,
						"Redirect to blacklisted domain",
						errors.WithErrorCode(errors.ErrorCodeStatusForbidden),
						errors.WithDebugInfo(debugInfo),
					)
					otelzap.Ctx(ctx).
						Debug("Got redirect on domain from blacklist")
					errCh <- err
					return
				}

				// reset per-request fields
				data.Content = ""
				data.Headers = nil
				data.StatusCode = 0
				data.ResponseSize = 0
				data.ResponseTime = 0
				data.Certificate = nil
				data.RequestHeaders = nil
				data.Cache = nil

				otelzap.Ctx(ctx).Debug("Got redirect")
				continue
			default:
				okCh <- true
				return
			}
		}

		errCh <- errors.New(
			errors.ErrorTypeNetwork,
			"Too many redirects",
			errors.WithErrorCode(errors.ErrorCodeTooManyRedirects),
			errors.WithDebugInfo(debugInfo),
		)
	}()

	select {
	case <-okCh:
		return data, nil
	case err := <-errCh:
		return data, f.handleError(err, debugInfo)
	case <-ctx.Done():
		return data, errors.New(
			errors.ErrorTypeNetwork,
			"Simple fetcher operation timed out",
			errors.WithErrorCode(errors.ErrorCodeSimpleTimeout),
			errors.WithDebugInfo(debugInfo),
			errors.WithInner(ctx.Err()),
		)
	}
}

func (f *SimpleFetcher) parseResponseBody(
	ctx context.Context,
	resp *resty.Response,
) (string, string, error) {
	tracer := otel.Tracer("scraper.fetcher")
	_, span := tracer.Start(ctx, "SimpleFetcher.parseResponseBody",
		trace.WithAttributes(
			attribute.Int("body_size", len(resp.Body())),
		),
	)
	defer span.End()

	content, encoding, err := util.ToUtf8(resp.Header(), resp.Body())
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
			errors.WithErrorCode(errors.ErrorCodeDnsNotFound),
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
	url string,
	opts FetchOptions,
) (*models.CacheEntry[models.CachedWebpage], error) {
	tracer := otel.Tracer("scraper.fetcher")
	ctx, span := tracer.Start(ctx, "SimpleFetcher.checkCache",
		trace.WithAttributes(
			attribute.String("url", url),
		),
	)
	defer span.End()

	if opts.ForceRefresh || f.cclient == nil {
		span.SetAttributes(attribute.Bool("cache_hit", false))
		return nil, nil
	}

	cached, err := f.cclient.GetWebpage(
		url,
		cache.CollectionFastRotateSimple,
	)
	if err != nil {
		span.RecordError(err)
		otelzap.S().Ctx(ctx).Warnw(
			"Fetching data from cache",
			"error", err,
		)
		return nil, nil
	}

	if cached != nil {
		span.SetAttributes(attribute.Bool("cache_hit", true))
		otelzap.Ctx(ctx).Debug("Using cached response")
	} else {
		span.SetAttributes(attribute.Bool("cache_hit", false))
	}

	return cached, nil
}
