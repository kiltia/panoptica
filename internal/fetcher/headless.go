package fetcher

import (
	"context"
	"encoding/base64"
	stderrors "errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"crawler/internal/config"
	"crawler/internal/errors"
	"crawler/internal/fetcher/cache"
	"crawler/internal/log"
	"crawler/internal/util"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

type HeadlessFetcher struct {
	// chromedp's browser context
	brCtx context.Context

	// chromedp's browser context [CancelFunc]
	brCancel context.CancelFunc

	// chromedp's browser allocation context
	allocCtx context.Context

	// chromedp's browser allocation context [CancelFunc]
	allocCancel context.CancelFunc

	// Fetcher's cache client
	cclient *cache.MongoClient

	// HTTP headers that fetcher sends with each request
	headers network.Headers
}

func NewHeadlessFetcher(
	parent context.Context,
	cclient *cache.MongoClient,
) (*HeadlessFetcher, error) {
	f := HeadlessFetcher{}

	f.cclient = cclient

	// define options for the allocator
	opts := append(
		chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoSandbox,
		chromedp.Flag(
			"headless",
			!config.AppConfig.Fetcher.Headless.ShowBrowser,
		),
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.Flag("blink-settings", fmt.Sprintf(
			"imagesEnabled=%t",
			config.AppConfig.Fetcher.Headless.ShowImages,
		)),
		chromedp.Flag(
			"incognito",
			config.AppConfig.Fetcher.Headless.Incognito,
		),
		chromedp.Flag(
			"ignore-certificate-errors",
			config.AppConfig.Fetcher.Headless.IgnoreCertificateErrors,
		),
		// NOTE(evgenymng): https://github.com/chromedp/chromedp/issues/557
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.ExecPath(
			config.AppConfig.Fetcher.Headless.ExecutablePath,
		),
	)

	// create a new allocator context for the browser
	f.allocCtx, f.allocCancel = chromedp.NewExecAllocator(parent, opts...)
	// create a browser context with the allocator
	f.brCtx, f.brCancel = chromedp.NewContext(
		f.allocCtx,
		chromedp.WithLogf(
			log.S.With(
				"context",
				map[string]string{"from": "chromedp"},
			).Debugf,
		),
	)

	// unpack and store the headers
	f.headers = network.Headers{
		"User-Agent":      config.AppConfig.Fetcher.Headless.HeadersConfig.UserAgent,
		"Accept":          config.AppConfig.Fetcher.Headless.HeadersConfig.Accept,
		"Accept-Encoding": config.AppConfig.Fetcher.Headless.HeadersConfig.AcceptEncoding,
		"Accept-Language": config.AppConfig.Fetcher.Headless.HeadersConfig.AcceptLanguage,
		"Upgrade-Insecure-Requests": fmt.Sprint(
			config.AppConfig.Fetcher.Headless.HeadersConfig.UpgradeInsecureRequests,
		),
		"Sec-Fetch-Dest": config.AppConfig.Fetcher.Headless.HeadersConfig.SecFetchDest,
		"Sec-Fetch-Mode": config.AppConfig.Fetcher.Headless.HeadersConfig.SecFetchMode,
		"Sec-Fetch-Site": config.AppConfig.Fetcher.Headless.HeadersConfig.SecFetchSite,
		"Sec-Fetch-User": config.AppConfig.Fetcher.Headless.HeadersConfig.SecFetchUser,
		"Cache-Control": fmt.Sprintf(
			"max-age=%d",
			config.AppConfig.Fetcher.Headless.HeadersConfig.CacheControlMaxAge,
		),
	}

	// call [Run] for the first time to initialize the browser
	err := chromedp.Run(f.brCtx)
	if err != nil {
		return nil, err
	}

	return &f, nil
}

func (f *HeadlessFetcher) Do(url string, opts FetchOptions) (
	data FetchData,
	err error,
) {
	logObject := log.L{
		Event:   log.LogEventHeadlessFetch,
		Url:     url,
		TraceId: opts.TraceId,
	}
	if f == nil {
		log.S.Errorw(
			"Attempt to perform headless browser fetch, "+
				"when it wasn't enabled in the first place.",
			logObject,
		)
		return data, errors.NewHeadlessNotEnabledError(
			map[string]any{},
		)
	}

	log.S.Debugw(
		"Performing fetching using headless browser",
		logObject,
	)

	if !opts.ForceRefresh && f.cclient != nil {
		cached, err := f.cclient.GetWebpage(url)
		if err != nil {
			lo := logObject
			lo.Error = err
			log.S.Warnw("Failed to fetch data from the cache", lo)
		} else if cached != nil {
			log.S.Debugw("Using cached response", logObject)
			data = FromCache(cached.Data)
			data.Cache = cached
			return data, nil
		}
	}

	data, err = f.headlessNavigate(url, opts.TraceId)
	data.HeadlessUsed = true
	data.UserAgent = config.AppConfig.Fetcher.Headless.HeadersConfig.UserAgent
	if err != nil {
		return data, err
	}

	if f.cclient != nil {
		err = f.cclient.UpsertWebpage(data.ToCache())
		if err != nil {
			lo := logObject
			lo.Error = err
			log.S.Warnw("Failed to store data in the cache", lo)
			err = nil
		}
	}
	return data, err
}

// Close all remaining connections, shutdown a headless
// browser, if there was one.
func (f *HeadlessFetcher) Close() {
	f.brCancel()
	f.allocCancel()
}

// Navigate to the specified URL and get page's content,
// execute JavaScript, follow redirects, and returns fetched data,
// or error, if any.
func (f *HeadlessFetcher) headlessNavigate(
	originalUrl, traceId string,
) (FetchData, error) {
	logObject := log.L{
		Event:   log.LogEventHeadlessFetch,
		Url:     originalUrl,
		TraceId: traceId,
	}

	navCtx, cancel := chromedp.NewContext(f.brCtx)
	defer cancel()

	okCh := make(chan FetchData, 1)
	errCh := make(chan error, 1)

	ctx, cancel := context.WithTimeout(
		navCtx,
		time.Duration(config.AppConfig.Fetcher.Headless.Timeout)*
			time.Second,
	)
	defer cancel()

	var data FetchData
	data.Redirects = append(data.Redirects, originalUrl)

	go func() {
		defer close(okCh)
		defer close(errCh)

		eventCtx, cancel := context.WithCancel(ctx)
		defer cancel()

		// NOTE(evgenymng): this is blocking by design
		chromedp.ListenTarget(eventCtx, func(ev any) {
			switch ev := ev.(type) {
			case *network.EventResponseReceived:
				if ev.Type == network.ResourceTypeDocument {
					lo := logObject
					lo.Extra = append(
						lo.Extra,
						"type", ev.Type,
						"status", ev.Response.Status,
					)
					log.S.Debugw("Registered responseReceived event", lo)

					networkHeaders := ev.Response.Headers
					respHeaders := http.Header{}
					for k, v := range networkHeaders {
						respHeaders.Add(k, v.(string))
					}
					data.StatusCode = int16(ev.Response.Status)
					data.ResponseSize = int64(ev.Response.EncodedDataLength)
					data.Headers = respHeaders
					data.FinalUrl = data.Redirects[len(data.Redirects)-1]
					// NOTE(evgenymng): There is no conventional way of
					// calculating response time in Chrome Debug Protocol.
					// I've tried to make calculations as close as possible to
					// what Resty actually does, and the results are very convincing.
					if ev.Response.Timing != nil {
						data.ResponseTime = (ev.Response.Timing.ConnectEnd - ev.Response.Timing.PushEnd) / 1000.0
					}
				}
			case *network.EventRequestWillBeSent:
				if ev.Type == network.ResourceTypeDocument {
					lo := logObject
					lo.Extra = append(
						lo.Extra,
						"type", ev.Type,
						"request_headers", data.RequestHeaders,
					)
					log.S.Debugw("Registered requestWillBeSent event", lo)

					// preare for the `responseReceived` event
					reqHeaders := http.Header{}
					for k, v := range ev.Request.Headers {
						reqHeaders.Add(k, v.(string))
					}
					// reset everything (in case we wouldn't get any response)
					data.RequestHeaders = reqHeaders
					data.Content = ""
					data.Headers = nil
					data.StatusCode = 0
					data.ResponseSize = 0
					data.ResponseTime = 0
					data.Certificate = nil
					data.Cache = nil
				}
			}
		})

		// listen for redirect events and track them
		redirectCtx, cancel := context.WithCancel(ctx)
		defer cancel()

		chromedp.ListenTarget(redirectCtx, func(ev any) {
			// NOTE(evgenymng): this is blocking by design
			if ev, ok := ev.(*page.EventFrameNavigated); ok {
				// NOTE(evgenymng): I guess, if a page has some embedded iframes and
				// they redirect >= 0 times, we might increase the counter a few
				// more times, but I'd say it's a feature.
				if ev.Frame.URL != originalUrl &&
					ev.Frame.URL != "about:blank" {
					lo := logObject
					lo.Url = ev.Frame.URL
					log.S.Debugw("Registered frameNavigated event", lo)

					redirectedUrl, _ := url.Parse(ev.Frame.URL)
					data.Redirects = append(
						data.Redirects,
						redirectedUrl.String(),
					)
					data.FinalUrl = redirectedUrl.String()
					if len(
						data.Redirects,
					) > config.AppConfig.Fetcher.Headless.MaxRedirects+1 {
						errCh <- errors.NewTooManyRedirectsError(map[string]any{})
						cancel()
						return
					}
					if util.Contains(blacklist, redirectedUrl.Host) {
						err := errors.NewBlackListRedirectError(
							map[string]any{},
						)
						lo.Error = err
						log.S.Debugw(
							"Got redirect to domain from the blacklist",
							lo,
						)
						errCh <- err
						cancel()
						return
					}
				}
			}
		})

		// tasks to navigate and wait for JavaScript execution
		tasks := chromedp.Tasks{
			network.Enable(),
			network.SetExtraHTTPHeaders(f.headers),
			chromedp.Navigate(originalUrl),
			chromedp.ActionFunc(func(ctx context.Context) error {
				// wait for JavaScript to hydrate the page after load
				jsCtx, cancel := context.WithTimeout(
					ctx,
					time.Duration(
						config.AppConfig.Fetcher.Headless.JsWaitTimeout,
					)*time.Second,
				)
				defer cancel()
				return chromedp.WaitReady("body", chromedp.ByQuery).Do(jsCtx)
			}),
			chromedp.ActionFunc(func(ctx context.Context) error {
				var currUrl string

				if err := chromedp.Location(&currUrl).Do(ctx); err != nil {
					return err
				}

				sslCert, err := network.GetCertificate(currUrl).Do(ctx)
				if err != nil {
					return err
				}

				if len(sslCert) > 0 {
					// decode the first certificate returned
					// (assuming the first one is the site's certificate)
					certBytes, err := base64.StdEncoding.DecodeString(
						sslCert[0],
					)
					if err != nil {
						logObject.Error = err
						log.S.Errorw(
							"Failed to decode certificate from base64",
							logObject,
						)
						return nil
					}

					data.Certificate = certBytes
				}
				return nil
			}),
			chromedp.OuterHTML("html", &data.Content),
		}

		if err := chromedp.Run(ctx, tasks); err != nil {
			errCh <- f.handleError(err, traceId, map[string]any{})
			return
		}

		okCh <- data
	}()

	select {
	case res := <-okCh:
		return res, nil
	case err := <-errCh:
		return data, err
	case <-ctx.Done():
		err := ctx.Err()
		// TODO(sokunkov): Fix after rebase
		return FetchData{}, errors.NewHeadlessTimeoutError(
			"Headless browser operation timed out",
			map[string]any{},
			err,
		)
	}
}

// This function tries to convert a generic [error] to
// the corresponding [CrawlerError] using error itself
// and a context.
//
// If it fails to convert the error, it simply logs it
// and returns the original error.
func (f *HeadlessFetcher) handleError(
	err error,
	traceId string,
	debugInfo map[string]any,
) *errors.CrawlerError {
	if cerr, ok := err.(*errors.CrawlerError); ok {
		return cerr
	}

	if stderrors.Is(err, context.DeadlineExceeded) {
		return errors.NewHeadlessTimeoutError(
			"JavaScript execution timed out",
			debugInfo,
			err,
		)
	}

	// NOTE(evgenymng): more codes at
	// https://source.chromium.org/chromium/chromium/src/+/main:net/base/net_error_list.h
	strErr := err.Error()
	if strings.Contains(strErr, "net::ERR_NAME_NOT_RESOLVED") {
		return errors.NewDnsError(debugInfo, err)
	} else if strings.Contains(strErr, "net::ERR_CERT") {
		return errors.NewCertificateError(
			"Something is wrong with the SSL certificate",
			debugInfo,
			err,
		)
	} else {
		var url string
		if diUrl, ok := debugInfo["url"]; ok {
			url = diUrl.(string)
		}
		log.S.Debugw(
			"Unknown error in headless error handling routine",
			log.L{
				Event:   log.LogEventHeadlessHandleError,
				Url:     url,
				Error:   err,
				TraceId: traceId,
			},
		)
		return errors.NewUnexpectedError(err.Error(), debugInfo, err)
	}
}
