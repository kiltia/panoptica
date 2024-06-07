package fetcher

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	stderrors "errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"crawler/internal/config"
	"crawler/internal/errors"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"go.uber.org/zap"
)

// Navigate to the specified URL and get page's content,
// execute JavaScript, follow redirects, and returns fetched data,
// or error, if any.
func (f *Fetcher) headlessNavigate(url string) (FetchData, error) {
	navCtx, cancel := chromedp.NewContext(f.brCtx)
	defer cancel()

	okCh := make(chan FetchData, 1)
	errCh := make(chan error, 1)
	errContext := map[string]any{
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
					zap.S().Debugw(
						"Registered responseReceived event",
						"type", ev.Type,
						"status", ev.Response.Status,
					)
					networkHeaders := ev.Response.Headers
					httpHeader := make(http.Header)
					for k, v := range networkHeaders {
						httpHeader.Add(k, v.(string))
					}
					data.StatusCode = int16(ev.Response.Status)
					data.ResponseSize = int64(ev.Response.EncodedDataLength)
					data.Headers = httpHeader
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
					zap.S().Debugw(
						"Registered frameNavigated event",
						"type", ev.Type,
						"url", ev.Frame.URL,
					)
					data.Redirects = append(data.Redirects, ev.Frame.URL)
					if len(
						data.Redirects,
					) > config.AppConfig.Fetcher.Headless.MaxRedirects+1 {
						errCh <- errors.NewTooManyRedirectsError(errContext)
						close(errCh)
						cancel()
					}
				}
			}
		})

		// task to navigate and wait for JavaScript execution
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
					// Decode the first certificate returned (assuming the first one is the site's certificate)
					certBytes, err := base64.StdEncoding.DecodeString(
						sslCert[0],
					)
					if err != nil {
						zap.S().Errorw(
							"Failed to decode certificate from base64",
							"url", currUrl,
							"statusUrl", url,
						)
						return nil
					}

					data.Certificate, err = x509.ParseCertificate(certBytes)
					if err != nil {
						zap.S().Errorw(
							"Failed to parse SSL cerficiate, continuing",
							"url", currUrl,
							"startUrl", url,
						)
					}
				}
				return nil
			}),
			chromedp.OuterHTML("html", &data.Content),
		}

		if err := chromedp.Run(ctx, tasks); err != nil {
			errCh <- f.handleHeadlessError(err, errContext)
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
			errContext,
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
func (f *Fetcher) handleHeadlessError(
	err error,
	ctx map[string]any,
) *errors.CrawlerError {
	if stderrors.Is(err, context.DeadlineExceeded) {
		return errors.NewHeadlessTimeoutError(
			"JavaScript execution timed out",
			ctx,
			err,
		)
	} else if strings.Contains(err.Error(), "net::ERR_NAME_NOT_RESOLVED") {
		return errors.NewDnsError(ctx, err)
	} else {
		zap.S().Debugw(
			"Unknown error in headless error handling routine",
			"err", err,
			"type", fmt.Sprintf("%T", err),
			"value", fmt.Sprintf("%v", err),
			"context", ctx,
		)
		return errors.NewUnexpectedError(ctx, err)
	}
}
