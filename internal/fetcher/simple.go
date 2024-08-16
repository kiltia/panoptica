package fetcher

import (
	"compress/gzip"
	"context"
	"crypto/tls"
	"crypto/x509"
	stderrors "errors"
	"fmt"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"crawler/internal/config"
	"crawler/internal/errors"
	"crawler/internal/fetcher/cache"
	"crawler/internal/fetcher/dlmanager"
	"crawler/internal/log"
	"crawler/internal/util"

	"github.com/go-resty/resty/v2"
	"github.com/temoto/robotstxt"
	"golang.org/x/net/publicsuffix"
)

type SimpleFetcher struct {
	// External HTTP session is used to perform HTTP requests
	// to remote websites.
	httpClient *resty.Client

	// Domain lock manager helps to conduct what's
	// called "ethical crawling".
	lockManager *dlmanager.DomainLockManager

	// Fetcher's context.
	ctx context.Context

	// Fetcher's context [CancelFunc].
	cancel context.CancelFunc

	// Fetcher's cache client.
	cacheClient *cache.MongoClient
}

func NewSimpleFetcher(
	ctx context.Context,
	cclient *cache.MongoClient,
) (*SimpleFetcher, error) {
	// TODO(evgenymng): custom DNS resolver?

	f := SimpleFetcher{}
	f.ctx = ctx
	f.cacheClient = cclient
	f.lockManager = dlmanager.New(ctx)

	// default headers
	headers := map[string]string{
		"User-Agent":      config.AppConfig.Fetcher.Simple.HeadersConfig.UserAgent,
		"Accept":          config.AppConfig.Fetcher.Simple.HeadersConfig.Accept,
		"Accept-Encoding": config.AppConfig.Fetcher.Simple.HeadersConfig.AcceptEncoding,
		"Accept-Language": config.AppConfig.Fetcher.Simple.HeadersConfig.AcceptLanguage,
		"Upgrade-Insecure-Requests": fmt.Sprint(
			config.AppConfig.Fetcher.Simple.HeadersConfig.UpgradeInsecureRequests,
		),
		"Sec-Fetch-Dest": config.AppConfig.Fetcher.Simple.HeadersConfig.SecFetchDest,
		"Sec-Fetch-Mode": config.AppConfig.Fetcher.Simple.HeadersConfig.SecFetchMode,
		"Sec-Fetch-Site": config.AppConfig.Fetcher.Simple.HeadersConfig.SecFetchSite,
		"Sec-Fetch-User": config.AppConfig.Fetcher.Simple.HeadersConfig.SecFetchUser,
		"Cache-Control": fmt.Sprintf(
			"max-age=%d",
			config.AppConfig.Fetcher.Simple.HeadersConfig.CacheControlMaxAge,
		),
	}

	// transport settings: connection pooling and keep-alive
	transport := &http.Transport{
		MaxIdleConns: config.AppConfig.Fetcher.Simple.MaxConnections,
		IdleConnTimeout: time.Duration(
			config.AppConfig.Fetcher.Simple.KeepAliveTimeout,
		) * time.Second,
		DisableKeepAlives: true,
		TLSClientConfig: &tls.Config{
			ClientSessionCache: nil,
			InsecureSkipVerify: true,
			VerifyPeerCertificate: func(rawCerts [][]byte, verifiedChains [][]*x509.Certificate) error {
				return nil
			},
		},
		TLSHandshakeTimeout: time.Duration(
			config.AppConfig.Fetcher.Simple.HandshakeTimeout,
		) * time.Second,
		DialContext: (&net.Dialer{
			KeepAlive: time.Duration(config.AppConfig.Fetcher.Simple.KeepAliveTimeout) * time.Second,
			Timeout:   time.Duration(config.AppConfig.Fetcher.Simple.HttpTimeout) * time.Second,
		}).DialContext,
	}

	// create a cookie jar
	options := cookiejar.Options{
		PublicSuffixList: publicsuffix.List,
	}
	jar, err := cookiejar.New(&options)
	if err != nil {
		logObject := log.L{Event: log.LogEventStartup, Error: err}
		log.S.Errorw("Cookie jar initialization failed", logObject)
		return nil, err
	}

	// main HTTP client
	f.httpClient = resty.New().
		SetTimeout(time.Duration(config.AppConfig.Fetcher.Simple.HttpTimeout) * time.Second).
		SetHeaders(headers).
		SetRetryCount(config.AppConfig.Fetcher.Simple.MaxRetries).
		SetCloseConnection(true).
		SetRedirectPolicy(resty.RedirectPolicyFunc(func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		})).
		SetCookieJar(jar).
		SetLogger(log.S.With("context", map[string]string{"from": "resty"})).
		SetDebug(false)

	f.httpClient.SetTransport(transport)
	return &f, nil
}

// Fetches content using regular HTTP client.
func (f *SimpleFetcher) Do(
	url string,
	opts FetchOptions,
) (FetchData, *cache.CacheResponse, error) {
	logObject := log.L{
		Url:     url,
		Event:   log.LogEventSimpleFetch,
		TraceId: opts.TraceId,
	}
	log.S.Debugw("Performing simple fetching", logObject)
	data, cached, err := f.simpleGet(url, opts)
	data.UserAgent = config.AppConfig.Fetcher.Simple.HeadersConfig.UserAgent
	return data, cached, err
}

// Navigate to the specified URL, follow redirects,
// and get page's content, response status code, or error, if any.
func (f *SimpleFetcher) simpleGet(
	origUrl string,
	opts FetchOptions,
) (
	data FetchData,
	cached *cache.CacheResponse,
	err error,
) {
	logObject := log.L{
		Url:     origUrl,
		Event:   log.LogEventSimpleFetch,
		TraceId: opts.TraceId,
	}
	debugInfo := map[string]any{
		"from": "resty",
		"url":  origUrl,
	}

	prevUrl := &url.URL{}
	currUrl, err := url.Parse(origUrl)
	if err != nil {
		return data, cached, err
	}

	okCh := make(chan bool, 1)
	errCh := make(chan error, 1)

	ctx, cancel := context.WithTimeout(
		f.ctx,
		time.Duration(config.AppConfig.Fetcher.Simple.Timeout)*time.Second,
	)
	defer cancel()

	go func() {
		defer close(okCh)
		defer close(errCh)
		for i := 0; i < config.AppConfig.Fetcher.Simple.MaxRedirects; i++ {
			currUrl = prevUrl.ResolveReference(currUrl)
			currUrlStr := currUrl.String()
			lo := logObject
			lo.Url = currUrlStr
			debugInfo["url"] = currUrlStr

			if !opts.ForceRefresh && f.cacheClient != nil {
				cached, err = f.cacheClient.Get(
					currUrlStr,
					cache.CollectionFastRotate,
					opts.Tag,
				)
				if err != nil {
					logObject.Error = err
					log.S.Errorw("Error in fetch request to cache", lo)
					errCh <- err
					return
				}

				if cached != nil {
					log.S.Debugw("Using cached response", lo)
					data = FromCache(cached.Data)
				}
			}

			if cached == nil {
				data.RequestHeaders = f.httpClient.Header
				if !opts.SkipRobotsCheck {
					log.S.Debugw("Performing robots.txt check", lo)
					robotsTxt, allowed, err := f.handleRobotsTxt(
						ctx, *currUrl, opts.Tag, debugInfo,
					)
					data.RobotsTxt = robotsTxt

					if !allowed {
						log.S.Debugw("robots.txt check failed", lo)
						errCh <- err
						return
					}

					if err != nil {
						log.S.Debugw(
							"Minor error in the robots.txt handling. "+
								"Recovered successfully",
							lo,
						)
					}
				}

				log.S.Debugw("Performing HTTP request", lo)
				resp, err := f.httpClient.SetDoNotParseResponse(true).
					R().
					SetContext(ctx).
					Get(currUrlStr)
				if err != nil {
					lo.Error = err
					log.S.Debugw("Error while fetching website content", lo)
					errCh <- err
					return
				}

				if resp.RawResponse.TLS != nil &&
					len(resp.RawResponse.TLS.PeerCertificates) > 0 {
					data.Certificate = resp.RawResponse.TLS.PeerCertificates[0].Raw
				}

				content, encoding, err := f.parseResponseBody(resp)
				if err != nil {
					lo.Error = err
					log.S.Debugw("Error while parsing website body", lo)
					errCh <- err
					return
				}
				data.Content = content
				data.Encoding = encoding

				data.Headers = resp.Header()
				data.StatusCode = int16(resp.StatusCode())
				data.FinalUrl = resp.Request.URL
				data.ResponseSize = int64(len(content))
				data.ResponseTime = resp.Time().Seconds()
				if f.cacheClient != nil {
					cached, err = f.cacheClient.Upsert(
						currUrlStr,
						data.ToCache(),
						cache.CollectionFastRotate,
						opts.Tag,
					)
					if err != nil {
						lo.Error = err
						log.S.Errorw(
							"Error adding request to the cache",
							lo,
						)
						errCh <- err
						return
					}
				}
			}

			data.Redirects = append(data.Redirects, currUrlStr)
			switch {
			case data.StatusCode == 429:
				errCh <- errors.NewStatusTooManyRequestsError("Website responded with 429", debugInfo)
				return
			case data.StatusCode == 403:
				errCh <- errors.NewStatusForbiddenError("Website responded with 403", debugInfo)
				return
			case data.StatusCode >= 300 && data.StatusCode < 400:
				prevUrl = currUrl
				currUrl, err = url.Parse(data.Headers.Get("Location"))
				if err != nil {
					lo.Error = err
					log.S.Errorw(
						"Error retrieving redirect location from headers after GET",
						lo,
					)
					errCh <- err
					return
				}

				lo.Extra = append(
					lo.Extra,
					"status", data.StatusCode,
					"location", currUrl.String(),
				)
				if util.Contains(blacklist, currUrl.Host) {
					err = errors.NewBlackListRedirectError(debugInfo)
					lo.Error = err
					log.S.Debugw("Got redirect on domain from blacklist", lo)
					errCh <- err
					return
				}

				// reset per-request fields
				cached = nil
				data.Content = ""
				data.Headers = nil
				data.StatusCode = 0
				data.ResponseSize = 0
				data.ResponseTime = 0
				data.Certificate = nil
				data.RequestHeaders = nil

				log.S.Debugw("Got redirect", lo)
				continue
			default:
				okCh <- true
				return
			}
		}

		errCh <- errors.NewTooManyRedirectsError(debugInfo)
	}()

	select {
	case <-okCh:
		return data, cached, nil
	case err := <-errCh:
		return data, cached, f.handleError(err, opts.TraceId, debugInfo)
	case <-ctx.Done():
		return data, cached, errors.NewSimpleTimeoutError(
			"Simple fetcher operation timed out",
			debugInfo,
			ctx.Err(),
		)
	}
}

func (f *SimpleFetcher) parseResponseBody(
	resp *resty.Response,
) (string, string, error) {
	rawBody := resp.RawResponse.Body
	defer rawBody.Close()

	contentType := resp.Header().Get("Content-Encoding")
	if strings.EqualFold(contentType, "gzip") &&
		resp.RawResponse.ContentLength != 0 {
		gzReader, err := gzip.NewReader(rawBody)
		if err != nil {
			return "", "", err
		}
		rawBody = gzReader
		gzReader.Close()
		gzReader = nil
	}
	content, encoding, err := util.ToUtf8(resp.Header(), rawBody)
	return content, encoding, err
}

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
	tag string,
	debugInfo map[string]any,
) (*string, bool, error) {
	robotsUrl := currUrl
	robotsUrl.Path = "/robots.txt"
	robotsUrlStr := robotsUrl.String()
	var cached *cache.CacheResponse
	var err error
	if f.cacheClient != nil {
		cached, err = f.cacheClient.Get(
			robotsUrl.String(),
			cache.CollectionRobots,
			tag,
		)
		if err != nil {
			return nil, true, errors.NewUnexpectedError(
				"Error fetching cached robots.txt",
				debugInfo,
				err,
			)
		}
	}

	// take robots.txt from the cache or fetch from the net
	var content *string
	var robots *robotstxt.RobotsData
	if cached != nil {
		if c, ok := cached.Data["robots"]; !ok {
			return nil, false, errors.NewUnexpectedError(
				"Cached response document is malformed",
				debugInfo,
			)
		} else {
			content = &c
		}
		robots, err = robotstxt.FromString(*content)
		if err != nil {
			return content, false, errors.NewUnexpectedError(
				"Failed to parse cached robots.txt",
				debugInfo,
				err,
			)
		}
	} else {
		resp, err := f.httpClient.R().SetContext(ctx).Get(robotsUrlStr)
		if err != nil {
			return nil, true, errors.NewUnexpectedError(
				"Error fetching robots.txt from the website. Allowing access",
				debugInfo,
				err,
			)
		}

		robotsBytes := resp.Body()
		robotsStr := string(robotsBytes)
		content = &robotsStr
		robots, err = robotstxt.FromStatusAndBytes(resp.StatusCode(), robotsBytes)
		if err != nil {
			return content,
				config.AppConfig.Fetcher.Simple.IgnoreRobotsParseErrors,
				errors.NewRobotsTxtParseError(debugInfo, err)
		}
		if f.cacheClient != nil {
			_, err = f.cacheClient.Upsert(
				robotsUrlStr,
				map[string]string{
					"robots": string(resp.Body()),
				},
				cache.CollectionRobots,
				tag,
			)
			if err != nil {
				return content, false, errors.NewUnexpectedError(
					"Error writing robots.txt to the cache",
					debugInfo,
					err,
				)
			}
		}
	}

	// group that matches crawler's user agent
	grp := robots.FindGroup(
		config.AppConfig.Fetcher.Simple.HeadersConfig.UserAgent,
	)
	if grp == nil {
		return content, true, nil
	}

	if !grp.Test(currUrl.Path) {
		return content, false, errors.NewDisallowedError(debugInfo)
	}

	if !config.AppConfig.Fetcher.Simple.IgnoreRobotsDelay &&
		grp.CrawlDelay != 0 {
		select {
		case <-f.lockManager.WaitDelay(currUrl.Host, grp.CrawlDelay):
		case <-ctx.Done():
			return content, false, ctx.Err()
		}
	}

	return content, true, nil
}

// This function tries to convert generic [error] to
// the corresponding [CrawlerError] using error itself
// and optionally a context.
//
// If it fails to convert the error, it simply logs it
// and wraps it into unexpected error.
func (f *SimpleFetcher) handleError(
	err error,
	traceId string,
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
		return errors.NewDnsError(debugInfo, err)
	} else if stderrors.As(err, &opErr) {
		opFields := debugInfo
		opFields["op"] = opErr.Op
		opFields["net"] = opErr.Net
		opFields["source"] = opErr.Source
		opFields["address"] = opErr.Addr
		return errors.NewNetworkOperationError("Could not establish connection", opFields, err)
	} else if stderrors.As(err, &addrErr) {
		addrFields := debugInfo
		addrFields["address"] = addrErr.Addr
		return errors.NewAddressError(addrErr.Error(), addrFields, err)
	} else if stderrors.As(err, &timeoutError) {
		return errors.NewSimpleTimeoutError("TLS handshake timeout reached", debugInfo, err)
	} else if stderrors.As(err, &unknownNetErr) {
		netFields := debugInfo
		netFields["network"] = unknownNetErr
		return errors.NewNetworkError(errors.ErrorCodeUnexpected, err.Error(), netFields, err)
	}

	strErr := err.Error()
	if strErr == "invalid byte in chunk length" {
		return errors.NewInvalidByteError(
			"Invalid byte in chunk length",
			debugInfo,
			err,
		)
	}

	var url string
	if diUrl, ok := debugInfo["url"]; ok {
		url = diUrl.(string)
	}
	log.S.Debugw(
		"Unknown error in simple error handling routine",
		log.L{
			Event:   log.LogEventSimpleFetch,
			Url:     url,
			Error:   err,
			TraceId: traceId,
		},
	)
	return errors.NewUnexpectedError(err.Error(), debugInfo, err)
}

func (f *SimpleFetcher) Close() {
	f.cancel()
}
