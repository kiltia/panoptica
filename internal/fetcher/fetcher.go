package fetcher

import (
	"context"

	"crawler/internal/config"

	"github.com/go-resty/resty/v2"
	"go.uber.org/zap"
)

// The [Fetcher] component of the Web Crawler.
//
// Its goal is to perform HTTP requests to remote websites
// and try to successfully retrieve pages' content.
type Fetcher struct {
	// External HTTP session is used to perform HTTP requests
	// to remote websites.
	httpClient *resty.Client

	// chromedp's browser context
	brCtx context.Context

	// chromedp's browser context brCancel func
	brCancel context.CancelFunc

	// chromedp's browser allocation context
	allocCtx context.Context

	// chromedp's browser allocation context cancel func
	allocCancel context.CancelFunc

	// Browser's user agent.
	browserUserAgent string
}

// Creates new [Fetcher] instance.
func New(ctx context.Context) *Fetcher {
	f := &Fetcher{}
	f.initHttpSession()
	if config.AppConfig.Fetcher.EnableHeadless {
		if err := f.initBrowser(ctx); err != nil {
			zap.S().Fatalw("Error in browser initialization", "err", err)
		}
	}
	return f
}

// Fetches request using regular HTTP client.
func (f *Fetcher) SimpleFetch(url string) (FetchData, error) {
	zap.S().Debugw("Performing simple HTTP request", "url", url)
	data, err := f.simpleGet(url)
	data.UserAgent = config.AppConfig.Fetcher.Simple.UserAgent
	return data, err
}

// Navigates to the URL using a headless browser and retrieves the page
// content and HTTP status code.
func (f *Fetcher) HeadlessFetch(url string) (FetchData, error) {
	if f.brCtx == nil {
		zap.S().Fatal(
			"Attempt to perform headless browser fetch " +
				"when it wasn't enabled in the first place.",
		)
	}

	zap.S().
		Debugw("Performing HTTP request using headless browser", "url", url)
	data, err := f.headlessNavigate(url)
	data.HeadlessUsed = true
	data.UserAgent = config.AppConfig.Fetcher.Headless.UserAgent
	return data, err
}

// Close all remaining connections, shutdown a headless
// browser, if there was one.
func (f *Fetcher) Close() {
	if config.AppConfig.Fetcher.EnableHeadless {
		defer f.allocCancel()
		defer f.brCancel() // NOTE(evgenymng): prob don't need to cancel both
	}
}
