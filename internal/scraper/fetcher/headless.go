package fetcher

import (
	"context"
	"encoding/base64"
	stderrors "errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"crawler/internal/cache"
	"crawler/internal/scraper/config"
	"crawler/pkg/errors"
	"crawler/pkg/models"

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

	// Fetcher's cache client
	cclient *cache.MongoClient

	// HTTP headers that fetcher sends with each request
	headers network.Headers

	cfg *config.HeadlessConfig
}

func NewHeadlessFetcher(
	ctx context.Context,
	cfg *config.HeadlessConfig,
	cclient *cache.MongoClient,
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
		cclient:     cclient,
		cfg:         cfg,
		allocCtx:    allocCtx,
		allocCancel: allocCancel,
		brCtx:       brCtx,
		brCancel:    brCancel,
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

func NewHeadlessRequestState() *HeadlessRequestState {
	return &HeadlessRequestState{
		requests:  make(map[string]RequestLifecycle),
		redirects: make([]string, 0),
		CertBytes: make([]byte, 0),
		Content:   "",
		currentId: "",
	}
}

// HeadlessRequestState is a struct that holds the state of headless request
// process.
// Note that it is not thread-safe and shouldn't be used in concurrent
// context.
type HeadlessRequestState struct {
	requests  map[string]RequestLifecycle
	redirects []string
	CertBytes []byte
	Content   string
	currentId string
}

func (rs *HeadlessRequestState) checkRedirect(ev *fetch.EventRequestPaused) {
	if rs.currentId == "" || rs.currentId == string(ev.RedirectedRequestID) {
		rs.redirects = append(rs.redirects, string(ev.NetworkID))
		rs.currentId = string(ev.NetworkID)
	}
}

func (rs *HeadlessRequestState) Add(ev any) {
	switch e := ev.(type) {
	case *fetch.EventRequestPaused:
		rl := rs.requests[string(e.NetworkID)]
		rl.RP = ev.(*fetch.EventRequestPaused)
		rs.requests[string(e.NetworkID)] = rl
		rs.checkRedirect(e)
	case *network.EventResponseReceived:
		rl := rs.requests[string(e.RequestID)]
		rl.RR = ev.(*network.EventResponseReceived)
		rs.requests[string(e.RequestID)] = rl
	case *network.EventLoadingFinished:
		rl := rs.requests[string(e.RequestID)]
		rl.LF = ev.(*network.EventLoadingFinished)
		rs.requests[string(e.RequestID)] = rl
	case *network.EventRequestWillBeSent:
		rl := rs.requests[string(e.RequestID)]
		rl.RWBS = ev.(*network.EventRequestWillBeSent)
		rs.requests[string(e.RequestID)] = rl
	}
}

func (rs *HeadlessRequestState) GetFetchResult() models.FetcherResult {
	redirectUrls := make([]string, len(rs.redirects))
	for i, redirect := range rs.redirects {
		redirectUrls[i] = rs.requests[redirect].RP.Request.URL
	}

	// Context not available here, using regular zap
	zap.S().Debug(rs.currentId)
	lastRequest := rs.requests[rs.currentId]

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

	return models.FetcherResult{
		StatusCode:     int16(lastRequest.RR.Response.Status),
		Redirects:      redirectUrls,
		Url:            lastRequest.RP.Request.URL,
		ResponseSize:   int64(fullSize),
		ResponseTime:   responseTime.Seconds(),
		Headers:        respHeaders,
		Content:        rs.Content,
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
	url string,
	opts FetchOptions,
) (
	data models.FetcherResult,
	err error,
) {
	tracer := otel.Tracer("scraper.fetcher")
	ctx, span := tracer.Start(ctx, "HeadlessFetcher.Do",
		trace.WithAttributes(
			attribute.String("url", url),
			attribute.Bool("force_refresh", opts.ForceRefresh),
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

	data, err = f.headlessNavigate(ctx, url)
	data.HeadlessUsed = true
	data.UserAgent = headers.HeadlessUserAgent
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
			otelzap.S().
				Ctx(ctx).
				Warnw("Failed to store data in the cache", "error", err)
			err = nil
		}
	}
	return data, err
}

func (f *HeadlessFetcher) checkCache(
	ctx context.Context,
	url string,
	opts FetchOptions,
) (models.FetcherResult, bool, error) {
	tracer := otel.Tracer("scraper.fetcher")
	ctx, span := tracer.Start(ctx, "HeadlessFetcher.checkCache",
		trace.WithAttributes(
			attribute.String("url", url),
		),
	)
	defer span.End()

	if opts.ForceRefresh || f.cclient == nil {
		span.SetAttributes(attribute.Bool("cache_hit", false))
		otelzap.Ctx(ctx).Debug("Cache is not available")
		return models.FetcherResult{}, false, nil
	}

	cached, err := f.cclient.GetWebpage(
		url,
		cache.CollectionFastRotateHeadless,
	)
	if err != nil {
		span.RecordError(err)
		otelzap.S().
			Ctx(ctx).
			Warnw("Failed to fetch data from the cache", "error", err)
		span.SetAttributes(attribute.Bool("cache_hit", false))
		return models.FetcherResult{}, false, nil
	}

	if cached != nil {
		span.SetAttributes(attribute.Bool("cache_hit", true))
		otelzap.Ctx(ctx).Debug("Using cached response")
		data := models.FetcherResultFromCached(cached.Data)
		data.Cache = cached
		return data, true, nil
	}

	span.SetAttributes(attribute.Bool("cache_hit", false))
	return models.FetcherResult{}, false, nil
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
) (models.FetcherResult, error) {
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
		return models.FetcherResult{}, err
	}

	tabCtx, _ := chromedp.NewContext(f.brCtx)
	context.AfterFunc(timeoutCtx, func() {
		otelzap.Ctx(ctx).Debug("Headless context is done, closing tab context")
		_ = chromedp.Cancel(tabCtx)
	})

	wg := sync.WaitGroup{}
	state := NewHeadlessRequestState()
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
		return models.FetcherResult{}, f.handleError(err, map[string]any{})
	}

	return state.GetFetchResult(), nil
}

func navigateAction(
	ctx context.Context,
	requestUrl string,
) func(context.Context) error {
	return func(actionCtx context.Context) error {
		tracer := otel.Tracer("scraper.fetcher")
		_, span := tracer.Start(ctx, "HeadlessFetcher.navigate",
			trace.WithAttributes(
				attribute.String("url", requestUrl),
			),
		)
		defer span.End()

		err := chromedp.Navigate(requestUrl).Do(actionCtx)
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
	debugInfo map[string]any,
) *errors.CrawlerError {
	if cerr, ok := err.(*errors.CrawlerError); ok {
		return cerr
	}

	if stderrors.Is(err, context.Canceled) {
		return errors.New(
			errors.ErrorTypeNetwork,
			"Headless request is timed out",
			errors.WithErrorCode(errors.ErrorCodeHeadlessTimeout),
			errors.WithDebugInfo(debugInfo),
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
			errors.WithErrorCode(errors.ErrorCodeDnsNotFound),
			errors.WithDebugInfo(debugInfo),
			errors.WithInner(err),
		)
	} else if strings.Contains(strErr, "net::ERR_CERT") {
		return errors.New(
			errors.ErrorTypeNetwork,
			"Something is wrong with the SSL certificate",
			errors.WithErrorCode(errors.ErrorCodeCertificateError),
			errors.WithDebugInfo(debugInfo),
			errors.WithInner(err),
		)
	} else if strings.Contains(strErr, "net:ERR_BLOCKED_BY_CLIENT") {
		return errors.New(
			errors.ErrorTypeNetwork,
			"Request blocked by client",
			errors.WithErrorCode(errors.ErrorCodeBlockedByClient),
			errors.WithDebugInfo(debugInfo),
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
			errors.WithDebugInfo(debugInfo),
			errors.WithInner(err),
		)
	}
}
