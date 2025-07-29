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
	"go.uber.org/zap"
	"golang.org/x/net/publicsuffix"
)

type SimpleFetcher struct {
	// External HTTP session is used to perform HTTP requests
	// to remote websites.
	httpClient *resty.Client

	// Fetcher's cache client.
	cclient *cache.MongoClient
}

func NewSimpleFetcher(
	ctx context.Context,
	cclient *cache.MongoClient,
) (*SimpleFetcher, error) {
	f := SimpleFetcher{}
	f.cclient = cclient

	transport := &http.Transport{
		DisableKeepAlives: true,
		TLSClientConfig: &tls.Config{
			ClientSessionCache: nil,
			InsecureSkipVerify: true,
		},
		TLSHandshakeTimeout: 10 * time.Second,
		DialContext: (&net.Dialer{ // TCP connection options
			Timeout: config.C.Simple.Timeout,
		}).DialContext,
	}

	// create a cookie jar
	options := cookiejar.Options{
		PublicSuffixList: publicsuffix.List,
	}
	jar, err := cookiejar.New(&options)
	if err != nil {
		zap.S().Errorw(
			"Cookie jar initialization failed",
			"error", err,
		)
		return nil, err
	}

	// main HTTP client
	f.httpClient = resty.New().
		SetTimeout(config.C.Simple.Timeout).
		SetHeaders(headers.SimpleClientHeaders()).
		SetRetryCount(2).
		SetCloseConnection(true).
		SetRedirectPolicy(resty.RedirectPolicyFunc(func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		})).
		SetCookieJar(jar).
		SetDebug(false).
		SetLogger(zap.S())

	f.httpClient.SetTransport(transport)
	return &f, nil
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
	robotsUrl := currUrl
	robotsUrl.Path = "/robots.txt"
	robotsUrlStr := robotsUrl.String()

	var cached *models.CacheEntry[models.CachedRobots]
	var err error
	if f.cclient != nil {
		cached, err = f.cclient.GetRobots(robotsUrlStr)
		if err != nil {
			zap.S().Warnw("Failed to fetch data from the cache", "error", err)
		}
	}

	var content string
	var robots *robotstxt.RobotsData
	if cached != nil { // parse from the cache
		content = cached.Data.Content
		robots, err = robotstxt.FromString(content)
		if err != nil {
			return &content, false, errors.New(
				errors.ErrorTypeUnexpected,
				"Failed to parse cached robots.txt",
				errors.WithDebugInfo(debugInfo),
				errors.WithInner(err),
			)
		}
	} else { // fetch from the web
		resp, err := f.httpClient.R().SetContext(ctx).Get(robotsUrlStr)
		if err != nil {
			return nil, true, errors.New(
				errors.ErrorTypeUnexpected,
				"Error fetching robots.txt from the website. Allowing access",
				errors.WithDebugInfo(debugInfo),
				errors.WithInner(err),
			)
		}

		robotsBytes := resp.Body()
		content = string(robotsBytes)
		robots, err = robotstxt.FromStatusAndBytes(resp.StatusCode(), robotsBytes)
		if err != nil {
			return &content,
				true,
				errors.New(
					errors.ErrorTypeContent,
					"Failed to parse robots.txt",
					errors.WithErrorCode(errors.ErrorCodeRobotsTxtParseError),
					errors.WithDebugInfo(debugInfo),
					errors.WithInner(err),
				)
		}

		if f.cclient != nil {
			content := string(resp.Body())
			data := models.CachedRobots{
				Url:     robotsUrlStr,
				Content: content,
			}
			if err = f.cclient.UpsertRobots(data); err != nil {
				return &content, false, errors.New(
					errors.ErrorTypeUnexpected,
					"Error writing robots.txt to the cache",
					errors.WithDebugInfo(debugInfo),
					errors.WithInner(err),
				)
			}
		}
	}

	// group that matches crawler's user agent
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
	origUrl string,
	opts FetchOptions,
) (
	data models.FetcherResult,
	err error,
) {
	data.UserAgent = headers.SimpleUserAgent
	debugInfo := map[string]any{
		"from": "resty",
		"url":  origUrl,
	}

	prevUrl := &url.URL{}
	currUrl, err := urls.ParseRawURL(origUrl)
	if err != nil {
		return data, err
	}

	okCh := make(chan bool, 1)
	errCh := make(chan error, 1)

	ctx, cancel := context.WithTimeout(
		ctx,
		// NOTE(evgenymng): Make sure we get a clear error message:
		// "dial tcp: timeout", or something similar to that. Not
		// just "context canceled".
		config.C.Simple.Timeout+1*time.Second,
	)
	defer cancel()

	go func() {
		defer close(okCh)
		defer close(errCh)
		for range config.C.Simple.MaxRedirects {
			currUrl = prevUrl.ResolveReference(currUrl)
			currUrlStr := currUrl.String()
			debugInfo["url"] = currUrlStr

			var cached *models.CacheEntry[models.CachedWebpage]
			if !opts.ForceRefresh && f.cclient != nil {
				cached, err = f.cclient.GetWebpage(
					currUrlStr,
					cache.CollectionFastRotateSimple,
				)
				if err != nil {
					zap.S().Warnw(
						"Failed to fetch data from the cache",
						"error", err,
					)
					err = nil
				} else if cached != nil {
					zap.S().Debug("Using cached response")
					data = models.FetcherResultFromCached(cached.Data)
					data.Cache = cached
				}
			}

			if cached == nil {
				data.RequestHeaders = f.httpClient.Header
				if !opts.SkipRobotsCheck {
					zap.S().Debug("Performing robots.txt check")
					robotsTxt, allowed, err := f.handleRobotsTxt(
						ctx, *currUrl, debugInfo,
					)
					data.RobotsTxt = robotsTxt

					if !allowed {
						zap.S().Debug("robots.txt check failed")
						errCh <- err
						return
					}

					if err != nil {
						zap.S().Debug(
							"Minor error in the robots.txt handling. " +
								"Recovered successfully",
						)
					}
				}

				zap.S().Debug("Performing HTTP request")
				resp, err := f.httpClient.
					R().
					SetContext(ctx).
					Get(currUrlStr)
				data.Headers = resp.Header()
				data.StatusCode = int16(resp.StatusCode())
				data.Url = resp.Request.URL
				data.ResponseSize = resp.Size()
				data.ResponseTime = resp.Time().Seconds()
				if err != nil {
					zap.S().Debug(
						"Error while fetching website content",
					)
					errCh <- err
					return
				}

				if resp.RawResponse.TLS != nil &&
					len(resp.RawResponse.TLS.PeerCertificates) > 0 {
					data.Certificate = resp.RawResponse.TLS.PeerCertificates[0].Raw
				}

				content, encoding, err := f.parseResponseBody(resp)
				if err != nil {
					zap.S().Debug(
						"Error while parsing website body",
					)
					errCh <- err
					return
				}
				data.Content = content
				data.Encoding = encoding

				if f.cclient != nil {
					err = f.cclient.UpsertWebpage(
						currUrlStr,
						data.ToCached(),
						cache.CollectionFastRotateSimple,
					)
					if err != nil {
						zap.S().Warnw(
							"Failed to store data in the cache",
							"error", err,
						)
					}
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
					errors.WithRetryable(),
				)
				return
			case data.StatusCode >= 300 && data.StatusCode < 400:
				prevUrl = currUrl
				currUrl, err = urls.ParseRawURL(data.Headers.Get("Location"))
				if err != nil {
					zap.S().Errorw(
						"Error retrieving redirect location from headers after GET",
						"error", err,
					)
					errCh <- err
					return
				}

				if slices.Contains(redirectBlacklist, currUrl.Host) {
					err = errors.New(
						errors.ErrorTypeNetwork,
						"Redirect to blacklisted domain",
						errors.WithErrorCode(errors.ErrorCodeStatusForbidden),
						errors.WithDebugInfo(debugInfo),
					)
					zap.S().Debug("Got redirect on domain from blacklist")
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

				zap.S().Debug("Got redirect")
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
			errors.WithRetryable(),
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
			errors.WithRetryable(),
		)
	}
}

func (f *SimpleFetcher) parseResponseBody(
	resp *resty.Response,
) (string, string, error) {
	content, encoding, err := util.ToUtf8(resp.Header(), resp.Body())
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
			"DNS resolution failed",
			errors.WithErrorCode(errors.ErrorCodeDnsNotFound),
			errors.WithDebugInfo(debugInfo),
			errors.WithInner(err),
			errors.WithRetryable(),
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
			errors.WithRetryable(),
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
			errors.WithRetryable(),
		)
	} else if stderrors.As(err, &timeoutError) {
		return errors.New(
			errors.ErrorTypeNetwork,
			"TLS handshake timeout reached",
			errors.WithErrorCode(errors.ErrorCodeSimpleTimeout),
			errors.WithDebugInfo(debugInfo),
			errors.WithInner(err),
			errors.WithRetryable(),
		)
	} else if stderrors.As(err, &unknownNetErr) {
		netFields := debugInfo
		netFields["network"] = unknownNetErr
		return errors.New(
			errors.ErrorTypeNetwork,
			err.Error(),
			errors.WithDebugInfo(netFields),
			errors.WithInner(err),
			errors.WithRetryable(),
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
			errors.WithRetryable(),
		)
	}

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
