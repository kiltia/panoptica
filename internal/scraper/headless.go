package scraper

import (
	"context"
	"encoding/base64"
	stderrors "errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"crawler/internal/mongodb"
	"crawler/internal/scraper/config"
	"crawler/pkg/errors"
	"crawler/pkg/scraper"

	"crawler/pkg/headers"

	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

type HeadlessFetcher struct {
	swapBarrier atomic.Value // chan struct{}

	// chromedp's browser context
	brCtx context.Context

	// chromedp's browser context [CancelFunc]
	brCancel context.CancelFunc

	// chromedp's browser allocation context
	allocCtx context.Context

	// chromedp's browser allocation context [CancelFunc]
	allocCancel context.CancelFunc

	pageCache PageCache

	// HTTP headers that fetcher sends with each request
	headers network.Headers

	cfg *config.HeadlessConfig
}

func NewHeadlessScraper(
	ctx context.Context,
	cfg *config.HeadlessConfig,
	pageCache PageCache,
) (*HeadlessFetcher, error) {
	// define options for the allocator
	opts := append(
		chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoSandbox,
		chromedp.Flag(
			"headless",
			!cfg.ShowBrowser,
		),
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.Flag("blink-settings", fmt.Sprintf(
			"imagesEnabled=%t",
			cfg.RenderImages,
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
			cfg.ExecutablePath,
		),
	)

	// create a new allocator context for the browser
	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, opts...)
	// create a browser context with the allocator
	brCtx, brCancel := chromedp.NewContext(
		allocCtx,
	)

	ch := make(chan struct{})
	close(ch)
	swapBarrier := atomic.Value{}
	swapBarrier.Store(ch)

	// call [Run] for the first time to initialize the browser
	err := chromedp.Run(brCtx)
	if err != nil {
		return nil, err
	}

	return &HeadlessFetcher{
		cfg:         cfg,
		allocCtx:    allocCtx,
		allocCancel: allocCancel,
		brCtx:       brCtx,
		brCancel:    brCancel,
		pageCache:   pageCache,
		headers:     headers.HeadlessClientHeaders(),
		swapBarrier: swapBarrier,
	}, nil
}

type RequestLifecycle struct {
	RWBS *network.EventRequestWillBeSent
	RP   *fetch.EventRequestPaused
	RR   *network.EventResponseReceived
	LF   *network.EventLoadingFinished
}

type RequestKey = network.RequestID

func newHeadlessRequestState() *HeadlessRequestState {
	return &HeadlessRequestState{
		redirects: []RequestLifecycle{},
		CertBytes: make([]byte, 0),
		Content:   "",
		mainID:    "",
	}
}

// HeadlessRequestState is a struct that holds the state of headless request
// process.
// Note that it is not thread-safe and shouldn't be used in concurrent
// context.
type HeadlessRequestState struct {
	redirects []RequestLifecycle
	CertBytes []byte
	Content   string
	mainID    RequestKey
}

func (rs *HeadlessRequestState) checkRedirect(ev *fetch.EventRequestPaused) {
	// if rs.currentID == "" || ev.RedirectedRequestID == fetch.RequestID(rs.currentID) {
	// 	zap.S().Debugw("Got redirect", "request_id", ev.NetworkID)
	// 	rs.redirects = append(rs.redirects, ev.RequestID)
	// 	rs.currentID = ev.RequestID
	// }
}

func (rs *HeadlessRequestState) Add(ev any) {
	switch e := ev.(type) {
	case *fetch.EventRequestPaused:
		if e.NetworkID != rs.mainID {
			break
		}
		zap.S().Debugw("Got RP event", "url", e.Request.URL, "request_id", e.NetworkID)
		rs.redirects[len(rs.redirects)-1].RP = e
		rs.checkRedirect(e)
	case *network.EventResponseReceived:
		if e.RequestID != rs.mainID {
			break
		}
		zap.S().Debugw("Got RR event", "url", e.Response.URL, "request_id", e.RequestID)
		rs.redirects[len(rs.redirects)-1].RR = e
	case *network.EventLoadingFinished:
		if e.RequestID != rs.mainID {
			break
		}
		rs.redirects[len(rs.redirects)-1].LF = e
	case *network.EventRequestWillBeSent:
		if rs.mainID == "" {
			rs.mainID = e.RequestID
		}
		if e.RequestID != rs.mainID {
			break
		}
		zap.S().Debugw("Got RWBS event", "url", e.Request.URL)

		rs.redirects = append(rs.redirects, RequestLifecycle{})
		rs.redirects[len(rs.redirects)-1].RWBS = e
	}
}

func (rs *HeadlessRequestState) GetFetchResult() scraper.FetcherResult {
	zap.S().Debug("Collecting fetch result")
	zap.S().Debugf("Got %v redirects in total", len(rs.redirects))
	redirects := make([]string, len(rs.redirects))
	for i, redirect := range rs.redirects {
		redirects[i] = redirect.RP.Request.URL
	}

	lastRequest := rs.redirects[len(rs.redirects)-1]

	if lastRequest.RR == nil {
		panic("empty rr")
	}

	if lastRequest.RR.Response == nil {
		panic("empty response")
	}

	responseHeaders := lastRequest.RR.Response.Headers
	respHeaders := http.Header{}
	for k, v := range responseHeaders {
		respHeaders.Add(k, v.(string))
	}

	requestHeaders := lastRequest.RP.Request.Headers
	reqHeaders := http.Header{}
	for k, v := range requestHeaders {
		reqHeaders.Add(k, v.(string))
	}

	fullSize := len(rs.Content)
	responseTime := lastRequest.LF.Timestamp.Time().
		Sub(lastRequest.RWBS.Timestamp.Time())

	size := int64(fullSize)
	time := responseTime.Seconds()
	status := int16(lastRequest.RR.Response.Status)

	return scraper.FetcherResult{
		StatusCode:     status,
		Redirects:      redirects,
		FinalURL:       lastRequest.RP.Request.URL,
		ResponseSize:   &size,
		ResponseTime:   &time,
		Headers:        respHeaders,
		Content:        &rs.Content,
		Certificate:    rs.CertBytes,
		RequestHeaders: reqHeaders,
	}
}

// This function is a workaround of headless chrome being crashed
// It uses a barrier synchronization (swapBarrier) to stop all request
// handlers and wait until this function renews the browser context
//
// Case 1: The browser context is active
// - swapBarrier is closed
// - handlers doesn't block and retrieve default value by <- operator
// Case 2: The browser context become dead (in case of crash, for example)
// - Healthcheck recieves a signal from f.brCtx.Done()
// - swapBarrier is re-initialized atomically and opened
// - handlers blocks on reading a value from swapBarrier
// Case 3: The browser context is re-initialized
// - swapBarrier is closed
// - all blocked handlers retrieve default value because swapBarrier is closed
// and continue its work
func (f *HeadlessFetcher) Healthcheck(ctx context.Context) {
	for {
		select {
		case <-f.brCtx.Done():
			otelzap.Ctx(ctx).
				Warn("Headless healthcheck detected dead chrome context, it will be recreated")
			ch := make(chan struct{})
			f.swapBarrier.Store(ch)
			f.brCtx, f.brCancel = chromedp.NewContext(
				f.allocCtx,
			)
			_ = chromedp.Run(f.brCtx)
			close(ch)
		case <-ctx.Done():
			return
		}
	}
}

func (f *HeadlessFetcher) Do(
	ctx context.Context,
	url *url.URL,
	opts scraper.FetchOptions,
) (
	data scraper.FetcherResult,
	err error,
) {
	tracer := otel.Tracer("scraper.fetcher")
	ctx, span := tracer.Start(ctx, "HeadlessFetcher.Do",
		trace.WithAttributes(
			attribute.String("url", url.String()),
			attribute.Bool("force_refresh", opts.ForceRefresh),
		),
	)
	defer func() {
		if err != nil {
			span.RecordError(err)
		}
		span.SetAttributes(
			attribute.Int("status_code", int(data.StatusCode)),
			attribute.String("final_url", data.FinalURL),
			attribute.Bool("cache_hit", data.Cache != nil),
		)
		span.End()
	}()

	if f == nil {
		return data, errors.New(
			errors.ErrorTypeFeature,
			"Attempt to perform headless browser fetch, when it wasn't enabled in the first place",
			errors.WithErrorCode(errors.ErrorCodeHeadlessNotEnabled),
		)
	}

	otelzap.Ctx(ctx).Debug("Performing fetching using headless browser")

	var cacheHit bool
	data, cacheHit, err = f.checkCache(ctx, url, opts)
	if cacheHit {
		return data, nil
	}

	data, err = f.headlessNavigate(ctx, url.String())
	data.HeadlessUsed = true
	data.UserAgent = headers.HeadlessUserAgent
	if err != nil {
		return data, err
	}

	if err := f.pageCache.UpsertWebpage(
		url,
		data.ToCached(),
	); err != nil {
		otelzap.S().
			Ctx(ctx).
			Warnw("Failed to store data in the cache", "error", err)
	}

	return data, nil
}

func (f *HeadlessFetcher) checkCache(
	ctx context.Context,
	url *url.URL,
	opts scraper.FetchOptions,
) (scraper.FetcherResult, bool, error) {
	tracer := otel.Tracer("scraper.fetcher")
	ctx, span := tracer.Start(ctx, "HeadlessFetcher.checkCache",
		trace.WithAttributes(
			attribute.String("url", url.String()),
		),
	)
	defer span.End()

	if opts.ForceRefresh {
		span.SetAttributes(attribute.Bool("cache_hit", false))
		otelzap.Ctx(ctx).Debug("Cache is not available")
		return scraper.FetcherResult{}, false, nil
	}

	cached, err := f.pageCache.GetWebpage(
		url,
		string(mongodb.CollectionFastRotateHeadless),
	)
	if err != nil {
		span.RecordError(err)
		otelzap.S().
			Ctx(ctx).
			Warnw("Failed to fetch data from the cache", "error", err)
		span.SetAttributes(attribute.Bool("cache_hit", false))
		return scraper.FetcherResult{}, false, nil
	}

	if cached != nil {
		span.SetAttributes(attribute.Bool("cache_hit", true))
		otelzap.Ctx(ctx).Debug("Using cached response")
		data := scraper.FetcherResultFromCached(cached)
		data.Cache = cached
		return data, true, nil
	}

	span.SetAttributes(attribute.Bool("cache_hit", false))
	return scraper.FetcherResult{}, false, nil
}

// Close all remaining connections, shutdown a headless
// browser, if there was one.
func (f *HeadlessFetcher) Close() {
	f.brCancel()
	f.allocCancel()
}

func extractCertificate(
	ctx context.Context,
) ([]byte, error) {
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
			return nil, err
		}

		return certBytes, nil
	}
	return nil, err
}

func (f HeadlessFetcher) waitForBrowser(ctx context.Context) error {
	select {
	case <-f.swapBarrier.Load().(chan struct{}):
	case <-ctx.Done():
		return ctx.Err()
	}
	return nil
}

// Navigate to the specified URL and get page's content,
// execute JavaScript, follow redirects, and returns fetched data,
// or error, if any.
func (f *HeadlessFetcher) headlessNavigate(
	ctx context.Context,
	requestUrl string,
) (scraper.FetcherResult, error) {
	tracer := otel.Tracer("scraper.fetcher")
	ctx, span := tracer.Start(ctx, "HeadlessFetcher.headlessNavigate")
	defer span.End()

	timeoutCtx, cancel := context.WithTimeout(ctx, f.cfg.Timeout)
	defer cancel()

	// NOTE(nrydanov): This is required as the headless browser sometimes
	// crashes. If it happens, it restarts the browser, but all started
	// requrests are stopped until the browser is restarted.
	err := f.waitForBrowser(timeoutCtx)
	if err != nil {
		return scraper.FetcherResult{}, err
	}

	tabCtx, _ := chromedp.NewContext(f.brCtx)
	context.AfterFunc(timeoutCtx, func() {
		otelzap.Ctx(ctx).Debug("Headless context is done, closing tab context")
		_ = chromedp.Cancel(tabCtx)
	})

	wg := sync.WaitGroup{}
	state := newHeadlessRequestState()
	chromedp.ListenTarget(tabCtx, func(ev any) {
		state.Add(ev)
		switch e := ev.(type) {
		case *fetch.EventRequestPaused:
			wg.Add(1)
			go func() {
				defer wg.Done()
				otelzap.Ctx(ctx).Debug("OutgoingRequestHandler event handled")
				outgoingRequestHandler(ctx, tabCtx, e)
			}()
		}
	})

	// tasks to navigate and wait for JavaScript execution
	tasks := chromedp.Tasks{
		network.Enable(),
		fetch.Enable(),
		network.SetCacheDisabled(true),
		network.SetExtraHTTPHeaders(f.headers),
		chromedp.ActionFunc(navigateAction(ctx, requestUrl)),
		chromedp.ActionFunc(extractCertificateAction(ctx, state)),
		chromedp.ActionFunc(syncAction(ctx, &wg, f.cfg.NetworkTimeout)),
		// Waiting Javascript to hydrate the page after load
		chromedp.ActionFunc(hydrateAction(ctx)),
		chromedp.ActionFunc(extractDOMAction(ctx, &state.Content)),
	}
	if err := chromedp.Run(tabCtx, tasks); err != nil {
		otelzap.S().
			Ctx(ctx).
			Debugw("Error occured while running headless", "error", err)
		return scraper.FetcherResult{}, f.handleError(err)
	}

	return state.GetFetchResult(), nil
}

func navigateAction(
	ctx context.Context,
	requestURL string,
) func(context.Context) error {
	return func(actionCtx context.Context) error {
		tracer := otel.Tracer("scraper.fetcher")
		_, span := tracer.Start(ctx, "HeadlessFetcher.navigate",
			trace.WithAttributes(
				attribute.String("url", requestURL),
			),
		)
		defer span.End()

		err := chromedp.Navigate(requestURL).Do(actionCtx)
		if err != nil {
			span.RecordError(err)
			otelzap.S().
				Ctx(ctx).
				Debugw("Error on navigating to the page", "error", err)
			return err
		}

		otelzap.Ctx(ctx).Debug("Navigated to the page")

		return nil
	}
}

func extractCertificateAction(
	ctx context.Context,
	state *HeadlessRequestState,
) func(context.Context) error {
	return func(actionCtx context.Context) error {
		certBytes, err := extractCertificate(actionCtx)
		if err != nil {
			return err
		}
		otelzap.Ctx(ctx).Debug("Extracted certificate")
		state.CertBytes = certBytes
		return nil
	}
}

func syncAction(
	ctx context.Context,
	wg *sync.WaitGroup,
	timeout time.Duration,
) func(context.Context) error {
	return func(actionCtx context.Context) error {
		ch := make(chan struct{})
		go func() {
			wg.Wait()
			ch <- struct{}{}
		}()

		select {
		case <-ch:
			otelzap.Ctx(ctx).Debug("All tasks are done")
			return nil
		case <-actionCtx.Done():
			otelzap.Ctx(ctx).Debug("Context is done, closing channel")
			return actionCtx.Err()
		case <-time.After(timeout):
			otelzap.Ctx(ctx).
				Warn("Timeout waiting for tasks to finish, the rest will be abandoned")
			return nil
		}
	}
}

func hydrateAction(ctx context.Context) func(context.Context) error {
	return func(actionCtx context.Context) error {
		tracer := otel.Tracer("scraper.fetcher")
		_, span := tracer.Start(ctx, "HeadlessFetcher.jsHydration")
		defer span.End()

		otelzap.Ctx(ctx).Debug("Waiting for JavaScript hydration")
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

		return chromedp.Evaluate(jsWaitForHydration, nil).Do(actionCtx)
	}
}

func extractDOMAction(
	ctx context.Context,
	content *string,
) func(context.Context) error {
	return func(actionCtx context.Context) error {
		tracer := otel.Tracer("scraper.fetcher")
		_, span := tracer.Start(ctx, "HeadlessFetcher.extractDOM")
		defer span.End()

		otelzap.Ctx(ctx).Debug("Extracting DOM content")
		err := chromedp.OuterHTML("html", content).Do(actionCtx)
		if err != nil {
			span.RecordError(err)
		} else {
			span.SetAttributes(attribute.Int("dom_size", len(*content)))
		}
		return err
	}
}

// This function tries to convert a generic [error] to
// the corresponding [ScraperError] using error itself
// and a context.
//
// If it fails to convert the error, it simply logs it
// and returns the original error.
func (f *HeadlessFetcher) handleError(
	err error,
) *errors.CrawlerError {
	if cerr, ok := err.(*errors.CrawlerError); ok {
		return cerr
	}

	if stderrors.Is(err, context.Canceled) {
		return errors.New(
			errors.ErrorTypeNetwork,
			"Headless request is timed out",
			errors.WithErrorCode(errors.ErrorCodeHeadlessTimeout),
			errors.WithInner(err),
		)
	}

	// NOTE(evgenymng): more codes at
	// https://source.chromium.org/chromium/chromium/src/+/main:net/base/net_error_list.h
	strErr := err.Error()
	if strings.Contains(strErr, "net::ERR_NAME_NOT_RESOLVED") {
		return errors.New(
			errors.ErrorTypeNetwork,
			"DNS resolution failed",
			errors.WithErrorCode(errors.ErrorCodeDNSNotFound),
			errors.WithInner(err),
		)
	} else if strings.Contains(strErr, "net::ERR_CERT") {
		return errors.New(
			errors.ErrorTypeNetwork,
			"Something is wrong with the SSL certificate",
			errors.WithErrorCode(errors.ErrorCodeCertificateError),
			errors.WithInner(err),
		)
	} else if strings.Contains(strErr, "net:ERR_BLOCKED_BY_CLIENT") {
		return errors.New(
			errors.ErrorTypeNetwork,
			"Request blocked by client",
			errors.WithErrorCode(errors.ErrorCodeBlockedByClient),
			errors.WithInner(err),
		)
	} else if strings.Contains(strErr, "net::ERR_CONNECTION_REFUSED") {
		return errors.New(
			errors.ErrorTypeNetwork,
			"Connection refused",
			errors.WithErrorCode(errors.ErrorCodeNetOpFailed),
			errors.WithInner(err),
		)
	} else {
		// No context available, use regular zap
		zap.S().Debug(
			"Unknown error in headless error handling routine",
		)
		return errors.New(
			errors.ErrorTypeUnexpected,
			err.Error(),
			errors.WithInner(err),
		)
	}
}
