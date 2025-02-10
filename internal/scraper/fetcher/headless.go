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
	"crawler/internal/scraper/errors"
	"crawler/internal/scraper/fetcher/cache"
	"crawler/pkg/log"

	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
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
			!config.C.Fetcher.Headless.ShowBrowser,
		),
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.Flag("blink-settings", fmt.Sprintf(
			"imagesEnabled=%t",
			config.C.Fetcher.Headless.ShowImages,
		)),
		chromedp.Flag(
			"incognito",
			config.C.Fetcher.Headless.Incognito,
		),
		chromedp.Flag(
			"ignore-certificate-errors",
			config.C.Fetcher.Headless.IgnoreCertificateErrors,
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
			config.C.Fetcher.Headless.ExecutablePath,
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
		"User-Agent":      config.C.Fetcher.Headless.HeadersConfig.UserAgent,
		"Accept":          config.C.Fetcher.Headless.HeadersConfig.Accept,
		"Accept-Encoding": config.C.Fetcher.Headless.HeadersConfig.AcceptEncoding,
		"Accept-Language": config.C.Fetcher.Headless.HeadersConfig.AcceptLanguage,
		"Upgrade-Insecure-Requests": fmt.Sprint(
			config.C.Fetcher.Headless.HeadersConfig.UpgradeInsecureRequests,
		),
		"Sec-Fetch-Dest": config.C.Fetcher.Headless.HeadersConfig.SecFetchDest,
		"Sec-Fetch-Mode": config.C.Fetcher.Headless.HeadersConfig.SecFetchMode,
		"Sec-Fetch-Site": config.C.Fetcher.Headless.HeadersConfig.SecFetchSite,
		"Sec-Fetch-User": config.C.Fetcher.Headless.HeadersConfig.SecFetchUser,
		"Cache-Control": fmt.Sprintf(
			"max-age=%d",
			config.C.Fetcher.Headless.HeadersConfig.CacheControlMaxAge,
		),
	}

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
	data FetchData,
	err error,
) {
	if f == nil {
		log.S.Error(
			"Attempt to perform headless browser fetch, " +
				"when it wasn't enabled in the first place.",
		)
		return data, errors.NewHeadlessNotEnabledError(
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
			log.S.Warn("Failed to fetch data from the cache")
		} else if cached != nil {
			log.S.Debug("Using cached response")
			data = FromCache(cached.Data)
			data.Cache = cached
			return data, nil
		}
	} else {
		log.S.Debug("Cache is not available")
	}

	data, err = f.headlessNavigate(ctx, url, opts.TraceId)
	data.HeadlessUsed = true
	data.UserAgent = config.C.Fetcher.Headless.HeadersConfig.UserAgent
	if err != nil {
		return data, err
	}

	if f.cclient != nil {
		err = f.cclient.UpsertWebpage(
			url,
			data.ToCache(),
			cache.CollectionFastRotateHeadless,
		)
		if err != nil {
			log.S.Warn("Failed to store data in the cache")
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
			log.S.Error(
				"Failed to decode certificate from base64",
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
) (FetchData, error) {
	headlessCtx, cancel := context.WithTimeout(
		ctx,
		time.Duration(config.C.Fetcher.Headless.Timeout)*
			time.Second,
	)
	defer cancel()
	tabCtx, tabCancel := chromedp.NewContext(f.brCtx)

	context.AfterFunc(headlessCtx, func() {
		log.S.Debug(
			"Headless context is done, closing tab context",
		)
		tabCancel()
	})

	var data FetchData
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
				log.S.Debug("Error on navigating to the page")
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
        })();`, config.C.Fetcher.Headless.JsWaitTimeout*1000)

			return chromedp.Evaluate(jsWaitForHydration, nil).Do(ctx)
		}),
		chromedp.OuterHTML("html", &data.Content),
	}

	if err := chromedp.Run(tabCtx, tasks); err != nil {
		log.S.Debug("Error occured while running headless")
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

	if stderrors.Is(err, context.Canceled) ||
		stderrors.Is(err, context.DeadlineExceeded) {
		log.S.Debug("Headless request is timed out")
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
	} else if strings.Contains(strErr, "net:ERR_BLOCKED_BY_CLIENT") {
		return errors.NewBlockedByClientError(
			debugInfo,
			err,
		)
	} else {
		log.S.Debug(
			"Unknown error in headless error handling routine",
		)
		return errors.NewUnexpectedError(err.Error(), debugInfo, err)
	}
}
