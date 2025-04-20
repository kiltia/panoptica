package fetcher

import (
	"context"
	"encoding/base64"
	stderrors "errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"crawler/internal/scraper/config"
	serr "crawler/internal/scraper/errors"
	"crawler/internal/scraper/fetcher/cache"
	"crawler/pkg/dto"
	"crawler/pkg/errors"
	"crawler/pkg/log"

	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"go.uber.org/zap"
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
			!config.C.Headless.ShowBrowser,
		),
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.Flag("blink-settings", fmt.Sprintf(
			"imagesEnabled=%t",
			config.C.Headless.RenderImages,
		)),
		chromedp.Flag(
			"ignore-certificate-errors",
			true,
		),
		chromedp.Flag(
			"allow-running-insecure-content",
			true,
		), // Allow HTTP + mixed content
		chromedp.Flag(
			"disable-extensions",
			true,
		), // Disable Chrome extensions

		// NOTE(evgenymng): https://github.com/chromedp/chromedp/issues/557
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.ExecPath(
			config.C.Headless.ExecutablePath,
		),
	)

	// create a new allocator context for the browser
	f.allocCtx, f.allocCancel = chromedp.NewExecAllocator(parent, opts...)
	// create a browser context with the allocator
	f.brCtx, f.brCancel = chromedp.NewContext(
		f.allocCtx,
		chromedp.WithLogf(log.S.Debugf),
	)

	f.headers = HeadlessClientHeaders()

	// call [Run] for the first time to initialize the browser
	err := chromedp.Run(f.brCtx)
	if err != nil {
		return nil, err
	}

	return &f, nil
}

func (f *HeadlessFetcher) Do(
	ctx context.Context,
	url string,
	opts FetchOptions,
) (
	data dto.FetcherResult,
	err error,
) {
	if f == nil {
		log.S.Error(
			"Attempt to perform headless browser fetch, " +
				"when it wasn't enabled in the first place.",
		)
		return data, serr.NewHeadlessNotEnabledError(
			map[string]any{},
		)
	}

	log.S.Debug("Performing fetching using headless browser")

	if !opts.ForceRefresh && f.cclient != nil {
		cached, err := f.cclient.GetWebpage(
			url,
			cache.CollectionFastRotateHeadless,
		)
		if err != nil {
			log.S.Warnw("Failed to fetch data from the cache", zap.Error(err))
		} else if cached != nil {
			log.S.Debug("Using cached response")
			data = dto.FetcherResultFromCached(cached.Data)
			data.Cache = cached
			return data, nil
		}
	} else {
		log.S.Debug("Cache is not available")
	}

	data, err = f.headlessNavigate(ctx, url, opts.TraceId)
	data.HeadlessUsed = true
	data.UserAgent = HeadlessUserAgent
	if err != nil {
		return data, err
	}

	if f.cclient != nil {
		err = f.cclient.UpsertWebpage(
			url,
			data.ToCached(),
			cache.CollectionFastRotateHeadless,
		)
		if err != nil {
			log.S.Warnw("Failed to store data in the cache", zap.Error(err))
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

func extractCertificate(ctx context.Context) ([]byte, error) {
	var currUrl string

	if err := chromedp.Location(&currUrl).Do(ctx); err != nil {
		return nil, err
	}

	sslCert, err := network.GetCertificate(currUrl).Do(ctx)
	if err != nil {
		return nil, err
	}

	if len(sslCert) > 0 {
		// decode the first certificate returned
		// (assuming the first one is the site's certificate)
		certBytes, err := base64.StdEncoding.DecodeString(
			sslCert[0],
		)
		if err != nil {
			log.S.Errorw(
				"Failed to decode certificate from base64",
				zap.Error(err),
			)
			return nil, err
		}

		return certBytes, nil
	}
	return nil, err
}

// Navigate to the specified URL and get page's content,
// execute JavaScript, follow redirects, and returns fetched data,
// or error, if any.
func (f *HeadlessFetcher) headlessNavigate(
	ctx context.Context,
	originalUrl, traceId string,
) (dto.FetcherResult, error) {
	headlessCtx, cancel := context.WithTimeout(
		ctx,
		config.C.Headless.Timeout,
	)
	defer cancel()
	tabCtx, tabCancel := chromedp.NewContext(f.brCtx)

	context.AfterFunc(headlessCtx, func() {
		log.S.Debug(
			"Headless context is done, closing tab context",
		)
		tabCancel()
	})

	var data dto.FetcherResult
	data.Redirects = append(data.Redirects, originalUrl)

	wg := sync.WaitGroup{}

	chromedp.ListenTarget(tabCtx, func(ev any) {
		switch e := ev.(type) {
		case *fetch.EventRequestPaused:
			wg.Add(1)
			go OutgoingRequestHandler(tabCtx, &wg, e)
		case *network.EventRequestWillBeSent:
			wg.Add(1)
			go RequestWillBeSentHandler(tabCtx, &wg, *e, &data)
		case *network.EventResponseReceived:
			wg.Add(1)
			go ResponseRecievedHandler(tabCtx, &wg, *e, &data)
		}
	})
	startTime := time.Now()

	// tasks to navigate and wait for JavaScript execution
	tasks := chromedp.Tasks{
		network.Enable(),
		network.SetCacheDisabled(true),
		network.SetExtraHTTPHeaders(f.headers),
		fetch.Enable(),
		chromedp.ActionFunc(func(ctx context.Context) error {
			err := chromedp.Navigate(originalUrl).Do(ctx)
			data.ResponseTime = time.Since(startTime).Seconds()
			if err != nil {
				log.S.Debug("Error on navigating to the page", zap.Error(err))
				return err
			}

			log.S.Debug("Navigated to the page")

			return nil
		}),
		chromedp.ActionFunc(func(ctx context.Context) error {
			certBytes, err := extractCertificate(ctx)
			if err != nil {
				return err
			}
			log.S.Debug("Extracted certificate")
			data.Certificate = certBytes
			return nil
		}),
		// Waiting for all network activity to finish
		chromedp.ActionFunc(func(ctx context.Context) error {
			wg.Wait()
			log.S.Debug("All network activity has been finished")
			return nil
		}),
		// Waiting Javascript to hydrate the page after load
		chromedp.ActionFunc(func(ctx context.Context) error {
			jsWaitForHydration := fmt.Sprintf(`
        (function() {
            return new Promise(resolve => {
                if (document.readyState === "complete") {
                    resolve(true);
                    return;
                }
                let timeout;
                let observer = new MutationObserver(() => {
                    clearTimeout(timeout);
                    timeout = setTimeout(() => {
                        observer.disconnect();
                        resolve(true);
                    }, 2000);
                });

                observer.observe(document.body || document.documentElement, { childList: true, subtree: true });

                setTimeout(() => {
                    observer.disconnect();
                    resolve(true);
                }, %d);
            });
        })();`, 30*1000)

			return chromedp.Evaluate(jsWaitForHydration, nil).Do(ctx)
		}),
		chromedp.OuterHTML("html", &data.Content),
	}

	if err := chromedp.Run(tabCtx, tasks); err != nil {
		log.S.Debug("Error occured while running headless", zap.Error(err))
		data.StatusCode = 0
		return data, f.handleError(err, traceId, map[string]any{})

	}

	return data, nil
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
		log.S.Debug("Headless request is timed out")
		return serr.NewHeadlessTimeoutError(
			"Headless request is timed out",
			debugInfo,
			err,
		)
	}

	// NOTE(evgenymng): more codes at
	// https://source.chromium.org/chromium/chromium/src/+/main:net/base/net_error_list.h
	strErr := err.Error()
	if strings.Contains(strErr, "net::ERR_NAME_NOT_RESOLVED") {
		return serr.NewDnsError(debugInfo, err)
	} else if strings.Contains(strErr, "net::ERR_CERT") {
		return serr.NewCertificateError(
			"Something is wrong with the SSL certificate",
			debugInfo,
			err,
		)
	} else if strings.Contains(strErr, "net:ERR_BLOCKED_BY_CLIENT") {
		return serr.NewBlockedByClientError(
			debugInfo,
			err,
		)
	} else {
		log.S.Debug(
			"Unknown error in headless error handling routine",
		)
		return serr.NewUnexpectedError(err.Error(), debugInfo, err)
	}
}
