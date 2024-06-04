package fetcher

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"crawler/internal/config"

	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/go-resty/resty/v2"
	"go.uber.org/zap"
)

func (f *Fetcher) initHttpSession() {
	// TODO(evgenymng): custom DNS resolver?
	// TODO(evgenymng): there might be problems here, needs testing

	zap.S().Debugw("Initializing and configuring HTTP client")

	// default headers
	headers := map[string]string{
		"Connection": "keep-alive",
		"Keep-Alive": fmt.Sprintf(
			"timeout=%d, max=%d",
			config.AppConfig.Fetcher.Http.KeepAliveTimeout,
			config.AppConfig.Fetcher.Http.MaxConnections,
		),
		"User-Agent": config.AppConfig.Fetcher.Http.UserAgent,
	}

	// transport settings: connection pooling and keep-alive
	transport := &http.Transport{
		MaxIdleConns: config.AppConfig.Fetcher.Http.MaxConnections,
		IdleConnTimeout: time.Duration(
			config.AppConfig.Fetcher.Http.KeepAliveTimeout,
		) * time.Second,
		TLSHandshakeTimeout: time.Duration(
			config.AppConfig.Fetcher.Http.HandshakeTimeout,
		) * time.Second,
		DialContext: (&net.Dialer{
			KeepAlive: time.Duration(config.AppConfig.Fetcher.Http.KeepAliveTimeout) * time.Second,
			Timeout:   time.Duration(config.AppConfig.Fetcher.Http.Timeout) * time.Second,
		}).DialContext,
	}

	// main HTTP client
	f.httpSession = resty.New().
		SetTimeout(time.Duration(config.AppConfig.Fetcher.Http.Timeout) * time.Second).
		SetHeaders(headers).
		SetRedirectPolicy(resty.FlexibleRedirectPolicy(10)).
		// NOTE(evgenymng): is that correct?
		SetRetryCount(3).
		// NOTE(evgenymng): is that correct?
		SetCloseConnection(true)

	f.httpSession.SetTransport(transport)
}

func (f *Fetcher) initBrowser(parent context.Context) error {
	// TODO(evgenymng): ability to set user-agent?

	zap.S().Debugw(
		"Initializing browser controls",
		"config", config.AppConfig.Fetcher.HeadlessConfig,
	)

	// define options for the allocator
	opts := append(
		chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoSandbox,
		chromedp.Flag(
			"headless",
			!config.AppConfig.Fetcher.HeadlessConfig.ShowBrowser,
		),
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.Flag("blink-settings", fmt.Sprintf(
			"imagesEnabled=%t",
			config.AppConfig.Fetcher.HeadlessConfig.ShowImages,
		)),
		chromedp.Flag(
			"incognito",
			config.AppConfig.Fetcher.HeadlessConfig.Incognito,
		),
		chromedp.ExecPath(
			config.AppConfig.Fetcher.HeadlessConfig.ExecutablePath,
		),
	)
	// create a new allocator context for the browser
	f.allocCtx, f.allocCancel = chromedp.NewExecAllocator(parent, opts...)
	// create a browser context with the allocator
	f.brCtx, f.brCancel = chromedp.NewContext(
		f.allocCtx,
		chromedp.WithLogf(
			zap.S().With(
				"context",
				map[string]string{"from": "chromedp"},
			).Debugf,
		),
	)

	// call [Run] for the first time to initialize the browser
	err := chromedp.Run(f.brCtx)
	if err != nil {
		return err
	}

	zap.S().Debug("Closing all open tabs")
	if err := f.closeAllTabs(); err != nil {
		return err
	}

	// retrieve and store the user agent
	var userAgent string
	err = chromedp.Run(
		f.brCtx,
		chromedp.Evaluate(`navigator.userAgent`, &userAgent),
	)
	if err != nil {
		return err
	}
	zap.S().
		Debugw("Retrieved browser User-Agent", "user_agent", f.browserUserAgent)
	return nil
}

func (f *Fetcher) closeAllTabs() error {
	// list all tabs in the browser
	var targets []*target.Info
	tasks := append(
		chromedp.Tasks{},
		chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			targets, err = chromedp.Targets(ctx)
			return err
		}),
	)
	if err := chromedp.Run(f.brCtx, tasks); err != nil {
		return err
	}

	// close tabs not associated with the main context
	// NOTE(evgenymng): we do this, because when the first tab is closed
	// (main context is cancelled), the browser is closed as well.
	for _, t := range targets {
		if t.TargetID != chromedp.FromContext(f.brCtx).Target.TargetID {
			// cancel tab's context to close the tab
			closeCtx, closeCancel := chromedp.NewContext(
				f.brCtx,
				chromedp.WithTargetID(t.TargetID),
			)
			defer closeCancel()
			if err := chromedp.Run(closeCtx, chromedp.ActionFunc(chromedp.Cancel)); err != nil {
				zap.S().
					Errorw("Failed to close a browser tab", "target_id", t.TargetID, "err", err)
			}
		}
	}

	return nil
}
