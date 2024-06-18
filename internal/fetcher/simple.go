package fetcher

import (
	"context"
	"crypto/tls"
	stderrors "errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"crawler/internal/config"
	"crawler/internal/errors"
	"crawler/internal/fetcher/cache"
	"crawler/internal/fetcher/dlmanager"
	"crawler/internal/logging"

	"github.com/go-resty/resty/v2"
	"github.com/temoto/robotstxt"
	"go.uber.org/zap"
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
) *SimpleFetcher {
	// TODO(evgenymng): custom DNS resolver?

	f := SimpleFetcher{}
	f.ctx = ctx
	f.cacheClient = cclient

	logging.Logger.Debugw("Initializing the domain lock manager")
	f.lockManager = dlmanager.New(ctx)

	logging.Logger.Debugw(
		"Initializing and configuring HTTP client",
		"params", config.AppConfig.Fetcher.Simple,
	)

	// default headers
	headers := map[string]string{
		"Connection": "keep-alive",
		"Keep-Alive": fmt.Sprintf(
			"timeout=%d, max=%d",
			config.AppConfig.Fetcher.Simple.KeepAliveTimeout,
			config.AppConfig.Fetcher.Simple.MaxConnections,
		),
		"User-Agent": config.AppConfig.Fetcher.Simple.UserAgent,
	}

	// transport settings: connection pooling and keep-alive
	transport := &http.Transport{
		MaxIdleConns: config.AppConfig.Fetcher.Simple.MaxConnections,
		IdleConnTimeout: time.Duration(
			config.AppConfig.Fetcher.Simple.KeepAliveTimeout,
		) * time.Second,
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		TLSHandshakeTimeout: time.Duration(
			config.AppConfig.Fetcher.Simple.HandshakeTimeout,
		) * time.Second,
		DialContext: (&net.Dialer{
			KeepAlive: time.Duration(config.AppConfig.Fetcher.Simple.KeepAliveTimeout) * time.Second,
			Timeout:   time.Duration(config.AppConfig.Fetcher.Simple.HttpTimeout) * time.Second,
		}).DialContext,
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
		SetLogger(zap.NewNop().Sugar())

	f.httpClient.SetTransport(transport)
	return &f
}

// Fetches request using regular HTTP client.
func (f *SimpleFetcher) Do(
	url string,
	forceRefresh bool,
	tag string,
) (FetchData, *cache.CacheResponse, error) {
	logging.Logger.Debugw("Performing simple HTTP request", "url", url)
	data, cached, err := f.simpleGet(url, forceRefresh, tag)
	data.UserAgent = config.AppConfig.Fetcher.Simple.UserAgent
	return data, cached, err
}

// Navigate to the specified URL, follow redirects,
// and get page's content, response status code, or error, if any.
func (f *SimpleFetcher) simpleGet(
	origUrl string,
	forceRefresh bool,
	tag string,
) (FetchData, *cache.CacheResponse, error) {
	debugInfo := map[string]any{
		"from": "resty",
		"url":  origUrl,
	}

	var redirects []string
	prevUrl := &url.URL{}
	currUrl, err := url.Parse(origUrl)
	if err != nil {
		return FetchData{}, nil, nil
	}

	okCh := make(chan FetchData, 1)
	errCh := make(chan error, 1)
	ctx, cancel := context.WithTimeout(
		f.ctx,
		time.Duration(config.AppConfig.Fetcher.Simple.Timeout)*time.Second,
	)
	defer cancel()

	var cached *cache.CacheResponse
	go func() {
		var data FetchData

		for i := 0; i < config.AppConfig.Fetcher.Simple.MaxRedirects; i++ {
			debugInfo["url"] = currUrl.String()
			if !currUrl.IsAbs() {
				p := currUrl.Path
				currUrl = prevUrl
				currUrl.Path = p
			}
			currUrlStr := currUrl.String()

			if !forceRefresh {
				cached, err = f.cacheClient.Get(
					currUrlStr,
					cache.CollectionFastRotate,
					tag,
				)
				if err != nil {
					logging.Logger.Debugw(
						"Error in fetch request to MongoDB",
						"url", currUrlStr,
						"mode", "simple",
						"error", err.Error(),
						"event", "fetching",
					)
					errCh <- err
					close(errCh)
					return
				}

				if cached != nil {
					logging.Logger.Debugw(
						"Cache hit!",
						"url", currUrlStr,
						"mode", "simple",
						"event", "fetching",
					)
					(&data).FromCache(cached.Data)
				}
			}

			if cached == nil {
				if !config.AppConfig.Fetcher.Simple.IgnoreRobotsTxt {
                    allowed, err := f.handleRobotsTxt(ctx, *currUrl, tag, debugInfo)
                    if !allowed {
                        errCh <- err
                        close(errCh)
                        return
                    }

                    if err != nil {
                        logging.Logger.Debugw(
                            "Minor error in the robots.txt handling. "+
                                "Recovered successfully",
                            "url", currUrlStr,
                            "mode", "simple",
                            "error", err.Error(),
                            "event", "fetching",
                        )
				    }
                }

				resp, err := f.httpClient.R().SetContext(ctx).Get(currUrlStr)
				if err != nil {
					logging.Logger.Debugw(
						"GET request error",
						"url", currUrlStr,
						"mode", "simple",
						"error", err.Error(),
						"event", "fetching",
					)
					errCh <- err
					close(errCh)
					return
				}

				if resp.RawResponse.TLS != nil {
					if len(resp.RawResponse.TLS.PeerCertificates) > 0 {
						data.Certificate = resp.RawResponse.TLS.PeerCertificates[0].Raw
					}
				}

				data.Content = resp.String()
				data.Headers = resp.Header()
				data.StatusCode = int16(resp.StatusCode())
				data.Redirects = redirects
				data.FinalUrl = resp.Request.URL
				data.ResponseSize = resp.Size()

				cached, err = f.cacheClient.Upsert(
					currUrlStr,
					data.ToCache(),
					cache.CollectionFastRotate,
					tag,
				)
				if err != nil {
					logging.Logger.Debugw(
						"Error while adding data to MongoDB",
						"url", currUrlStr,
						"mode", "simple",
						"error", err.Error(),
						"event", "fetching",
					)
					errCh <- err
					close(errCh)
					return
				}
			}

			redirects = append(redirects, currUrlStr)
			if data.StatusCode >= 300 && data.StatusCode < 400 {
				prevUrl = currUrl
				currUrl, err = url.Parse(data.Headers.Get("Location"))
				if err != nil {
					logging.Logger.Debugw(
						"Error retrieving redirect location from headers after GET",
						"url", currUrlStr,
						"mode", "simple",
						"error", err.Error(),
						"event", "fetching",
					)
					errCh <- err
					close(errCh)
					return
				}
				continue
			}

			okCh <- data
			close(okCh)
			return
		}

		errCh <- errors.NewTooManyRedirectsError(debugInfo)
	}()

	select {
	case fd := <-okCh:
		return fd, cached, nil
	case err := <-errCh:
		return FetchData{}, cached, f.handleError(err, debugInfo)
	case <-ctx.Done():
		return FetchData{}, cached, errors.NewSimpleTimeoutError(
			"Simple fetcher operation timed out",
			debugInfo,
			ctx.Err(),
		)
	}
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
) (bool, error) {
	robotsUrl := currUrl
	robotsUrl.Path = "/robots.txt"
	robotsUrlStr := robotsUrl.String()
	cached, err := f.cacheClient.Get(
		robotsUrl.String(),
		cache.CollectionRobots,
		tag,
	)
	if err != nil {
		return true, errors.NewUnexpectedError(
            "Error fetching cached robots.txt.",
            debugInfo,
            err,
        )
	}

	// take robots.txt from the cache or fetch from the net
	var robots *robotstxt.RobotsData
	if cached != nil {
		content, ok := cached.Data["robots"]
		if !ok {
			return false, errors.NewUnexpectedError(
				"Cached response document is malformed",
				debugInfo,
			)
		}
		robots, err = robotstxt.FromString(content)
		if err != nil {
			return false, errors.NewUnexpectedError(
                "Failed to parse cached robots.txt",
                debugInfo,
                err,
            )
		}
	} else {
		resp, err := f.httpClient.R().SetContext(ctx).Get(robotsUrlStr)
		if err != nil {
			return true, errors.NewUnexpectedError(
                "Error fetching robots.txt from the website. Allowing access",
                debugInfo,
                err,
            )
		}

		robots, err = robotstxt.FromStatusAndBytes(resp.StatusCode(), resp.Body())
		if err != nil {
			return false, errors.NewRobotsTxtParseError(debugInfo, err)
		}

		_, err = f.cacheClient.Upsert(
			robotsUrl.String(),
			map[string]string{
				"robots": string(resp.Body()),
			},
			cache.CollectionRobots,
			tag,
		)
		if err != nil {
			return false, errors.NewUnexpectedError(
                "Error writing robots.txt to the cache",
                debugInfo,
                err,
            )
		}
	}

	// group that matches crawler's user agent
	grp := robots.FindGroup(config.AppConfig.Fetcher.Simple.UserAgent)
	if grp == nil {
		return true, nil
	}

	if !grp.Test(currUrl.Path) {
		logging.Logger.Debugw(
			"Banned from accessing a URL via robots.txt",
			"url", currUrl.String(),
		)
		return false, errors.NewDisallowedError(debugInfo)
	}

	if !config.AppConfig.Fetcher.Simple.IgnoreRobotsDelay &&
		grp.CrawlDelay != 0 {
		select {
		case <-f.lockManager.WaitDelay(currUrl.Host, grp.CrawlDelay):
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}

	return true, nil
}

// This function tries to convert generic [error] to
// the corresponding [CrawlerError] using error itself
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
		return errors.NewDnsError(debugInfo, err)
	} else if stderrors.As(err, &opErr) {
		opFields := debugInfo
		opFields["op"] = opErr.Op
		opFields["net"] = opErr.Net
		opFields["source"] = opErr.Source
		opFields["address"] = opErr.Addr
		return errors.NewNetworkOperationError("", opFields, err)
	} else if stderrors.As(err, &addrErr) {
		addrFields := debugInfo
		addrFields["address"] = addrErr.Addr
		return errors.NewAddressError("", addrFields, err)
	} else if stderrors.As(err, &timeoutError) {
		return errors.NewSimpleTimeoutError("TLS handshake timeout reached", debugInfo, err)
	} else if stderrors.As(err, &unknownNetErr) {
		netFields := debugInfo
		netFields["network"] = unknownNetErr
		return errors.NewNetworkError(errors.ErrorCodeUnexpected, "", netFields, err)
	}

	logging.Logger.Debugw(
		"Unknown error in simple error handling routine",
		"err", err,
		"type", fmt.Sprintf("%T", err),
		"value", fmt.Sprintf("%v", err),
		"debugInfo", debugInfo,
	)
	return errors.NewUnexpectedError("", debugInfo, err)
}

func (f *SimpleFetcher) Close() {
	f.cancel()
}
