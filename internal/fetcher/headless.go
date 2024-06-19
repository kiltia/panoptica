package fetcher

import (
	"context"
	"encoding/base64"
	stderrors "errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"crawler/internal/config"
	"crawler/internal/errors"
	"crawler/internal/fetcher/cache"
	"crawler/internal/logging"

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
		chromedp.UserAgent(config.AppConfig.Fetcher.Headless.UserAgent),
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
			logging.GetLogger().With(
				"context",
				map[string]string{"from": "chromedp"},
			).Debugf,
		),
	)

	// call [Run] for the first time to initialize the browser
	err := chromedp.Run(f.brCtx)
	if err != nil {
		return nil, err
	}

	return &f, nil
}

func (f *HeadlessFetcher) Do(url string, forceRefresh bool, tag string) (
	data FetchData,
	cached *cache.CacheResponse,
	err error,
) {
	logObject := logging.LogObject{Event: "headless_fetching", Url: url}
	if f.brCtx == nil {
		logging.Log(
			"fatal",
			"Attempt to perform headless browser fetch "+
				"when it wasn't enabled in the first place.",
			logObject,
		)
	}

	logging.Log(
		"debug",
		"Performing HTTP request using headless browser",
		logObject,
	)

	// TODO(sokunkov): Add tag, service, mod params
	if !forceRefresh {
		cached, err = f.cclient.Get(
			url,
			cache.CollectionFastRotate,
			tag,
		)
		if err != nil {
			return data, cached, err
		}

		if cached != nil {
			logging.Log("debug", "Cache hit!", logObject)
			(&data).FromCache(cached.Data)
			return data, cached, nil
		}
	}

	data, err = f.headlessNavigate(url)
	data.HeadlessUsed = true
	data.UserAgent = config.AppConfig.Fetcher.Headless.UserAgent
	if err != nil {
		return data, cached, err
	}

	cached, err = f.cclient.Upsert(
		url,
		data.ToCache(),
		cache.CollectionFastRotate,
		tag,
	)
	return data, cached, err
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
func (f *HeadlessFetcher) headlessNavigate(url string) (FetchData, error) {
	logObject := logging.LogObject{Event: "headless_fetching", Url: url}

	navCtx, cancel := chromedp.NewContext(f.brCtx)
	defer cancel()

	okCh := make(chan FetchData, 1)
	errCh := make(chan error, 1)
	debugInfo := map[string]any{
		"from": "headless",
		"url":  url,
	}

	ctx, cancel := context.WithTimeout(
		navCtx,
		time.Duration(config.AppConfig.Fetcher.Headless.Timeout)*
			time.Second,
	)
	defer cancel()

	go func() {
		var data FetchData
		data.Redirects = append(data.Redirects, url)

		chromedp.ListenTarget(ctx, func(ev any) {
			if ev, ok := ev.(*network.EventResponseReceived); ok {
				if ev.Type == network.ResourceTypeDocument {
					// NOTE(evgenymng): not perfect, but close enough
					logging.Log(
						"debug",
						"Registered responseReceived event",
						logObject.WithExtraFields(
							"type", ev.Type,
							"status", ev.Response.Status,
						),
					)
					networkHeaders := ev.Response.Headers
					httpHeader := make(http.Header)
					for k, v := range networkHeaders {
						httpHeader.Add(k, v.(string))
					}
					data.StatusCode = int16(ev.Response.Status)
					data.ResponseSize = int64(ev.Response.EncodedDataLength)
					data.Headers = httpHeader
					data.FinalUrl = url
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
				if ev.Frame.URL != url && ev.Frame.URL != "about:blank" {
					logObject.Url = ev.Frame.URL
					logging.Log(
						"debug",
						"Registered frameNavigated event",
						logObject,
					)
					data.Redirects = append(data.Redirects, ev.Frame.URL)
					if len(
						data.Redirects,
					) > config.AppConfig.Fetcher.Headless.MaxRedirects+1 {
						errCh <- errors.NewTooManyRedirectsError(debugInfo)
						close(errCh)
						cancel()
					}
				}
			}
		})

		// tasks to navigate and wait for JavaScript execution
		tasks := chromedp.Tasks{
			network.Enable(),
			chromedp.Navigate(url),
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
						logging.Log(
							"error",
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
			errCh <- f.handleError(err, debugInfo)
			close(errCh)
			return
		}

		okCh <- data
		close(okCh)
	}()

	select {
	case res := <-okCh:
		return res, nil
	case err := <-errCh:
		return FetchData{}, err
	case <-ctx.Done():
		err := ctx.Err()
		return FetchData{}, errors.NewHeadlessTimeoutError(
			"Headless browser operation timed out",
			debugInfo,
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
		logging.Log(
			"debug",
			"Unknown error in headless error handling routine",
			logging.LogObject{Event: "headless_fetching", Url: debugInfo["url"].(string), Error: err},
		)
		return errors.NewUnexpectedError("", debugInfo, err)
	}
}
