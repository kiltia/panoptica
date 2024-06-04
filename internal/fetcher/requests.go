package fetcher

import (
	"context"
	stderrors "errors"
	"fmt"
	"net"
	"strings"
	"time"

	"crawler/internal/config"
	"crawler/internal/errors"
	"crawler/internal/errors/ecodes"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"go.uber.org/zap"
)

type FetchData struct {
	Content    string `json:"content"`
	StatusCode int    `json:"status_code"`
}

// Navigate to the specified URL and get page's content,
// response status code, or error, if any.
func (f *Fetcher) simpleGet(url string) (string, int, error) {
	resp, err := f.httpSession.R().Get(url)
	if err != nil {
		context := map[string]any{
			"from": "resty",
			"url":  url,
		}

		// NOTE: writing in Go be like
		var dnsErr *net.DNSError
		var opErr *net.OpError
		var addrErr *net.AddrError
		var unknownNetErr *net.UnknownNetworkError

		if stderrors.As(err, &dnsErr) {
			repr := dnsErr.Error()
			return "", 0, errors.NewDnsError(
				&context,
				&repr,
				err,
			)
		} else if stderrors.As(err, &opErr) {
			opFields := context
			opFields["op"] = opErr.Op
			opFields["net"] = opErr.Net
			opFields["source"] = opErr.Source
			opFields["address"] = opErr.Addr
			repr := opErr.Error()
			return "", 0, errors.NewNetworkOperationError(
				nil,
				&opFields,
				&repr,
				err,
			)
		} else if stderrors.As(err, &addrErr) {
			addrFields := context
			addrFields["address"] = addrErr.Addr
			repr := addrErr.Error()
			return "", 0, errors.NewAddressError(
				nil,
				&addrFields,
				&repr,
				err,
			)
		} else if stderrors.As(err, &unknownNetErr) {
			netFields := context
			netFields["network"] = unknownNetErr
			repr := unknownNetErr.Error()
			return "", 0, errors.NewNetworkError(
				ecodes.Unexpected,
				nil,
				&netFields,
				&repr,
				err,
			)
		}

		repr := err.Error()
		return "", 0, errors.NewNetworkError(
			ecodes.Unexpected,
			nil,
			&context,
			&repr,
			err,
		)
	}
	return resp.String(), resp.StatusCode(), nil
}

// Navigate to the specified URL and get page's content,
// execute JavaScript, follow redirects, and returns fetched data,
// or error, if any.
func (f *Fetcher) headlessNavigate(url string) (*FetchData, error) {
	navCtx, cancel := chromedp.NewContext(f.brCtx)
	defer cancel()

	okCh := make(chan *FetchData, 1)
	errCh := make(chan error, 1)

	ctx, cancel := context.WithTimeout(
		navCtx,
		time.Duration(config.AppConfig.Fetcher.HeadlessConfig.Timeout)*
			time.Second,
	)
	defer cancel()

	errContext := map[string]any{
		"from": "headless",
		"url":  url,
	}

	go func() {
		var data FetchData

		chromedp.ListenTarget(ctx, func(ev any) {
			if ev, ok := ev.(*network.EventResponseReceived); ok {
				if ev.Type == network.ResourceTypeDocument {
					// NOTE(evgenymng): not perfect, but close enough
					zap.S().Debugw(
						"Registered responseReceived event",
						"type", ev.Type,
						"status", ev.Response.Status,
					)
					data.StatusCode = int(ev.Response.Status)
				}
			}
		})

		// listen for redirect events and count
		redirectCount := 0
		redirectCtx, cancel := context.WithCancel(ctx)
		defer cancel()

		chromedp.ListenTarget(redirectCtx, func(ev any) {
			// NOTE(evgenymng): this is blocking by design
			if ev, ok := ev.(*page.EventFrameNavigated); ok {
				// NOTE(evgenymng): I guess, if a page has some embedded iframes and
				// they redirect >= 0 times, we might increase the counter a few
				// more times, but I'd say it's a feature to sustain overall
				// redirect hygiene.
				if ev.Frame.URL != url {
					zap.S().Debugw(
						"Registered frameNavigated event",
						"type", ev.Type,
						"url", ev.Frame.URL,
					)
					redirectCount++
					if redirectCount > config.AppConfig.Fetcher.HeadlessConfig.MaxRedirects {
						errCh <- errors.NewTooManyRedirectsError(
							&errContext,
							nil,
						)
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
						config.AppConfig.Fetcher.HeadlessConfig.JsWaitTimeout,
					)*time.Second,
				)
				defer cancel()
				return chromedp.WaitReady("body", chromedp.ByQuery).Do(jsCtx)
			}),
			chromedp.OuterHTML("html", &data.Content),
		}

		if err := chromedp.Run(ctx, tasks); err != nil {
			if stderrors.Is(err, context.DeadlineExceeded) {
				reason := "JavaScript execution timed out"
				repr := err.Error()
				errCh <- errors.NewHeadlessTimeoutError(
					&reason,
					&errContext,
					&repr,
					err,
				)
			} else if strings.Contains(err.Error(), "net::ERR_NAME_NOT_RESOLVED") {
				repr := err.Error()
				errCh <- errors.NewDnsError(
					&errContext,
					&repr,
					err,
				)
			} else {
				zap.S().Debugw(
                    "Unhandled error in headless navigation routine",
                    "err", err,
                    "type", fmt.Sprintf("%T", err),
                    "value", fmt.Sprintf("%v", err),
                )
				errCh <- err
			}
			close(errCh)
			return
		}

		okCh <- &data
		close(okCh)
	}()

	select {
	case res := <-okCh:
		return res, nil
	case err := <-errCh:
		return nil, err
	case <-ctx.Done():
		reason := "Headless browser operation timed out"
		err := ctx.Err()
		repr := err.Error()
		return nil, errors.NewHeadlessTimeoutError(
			&reason,
			&errContext,
			&repr,
			err,
		)
	}
}
