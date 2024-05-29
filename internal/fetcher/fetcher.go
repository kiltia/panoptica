package fetcher

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"crawler/internal/config"

	"github.com/go-resty/resty/v2"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"go.uber.org/zap"
)

type Fetcher struct {
	// External HTTP session is used to perform HTTP requests
	// to remote websites.
	httpSession *resty.Client

	// The context the browser runs under.
	ctx    context.Context
	cancel context.CancelFunc

	// Rod's browser object.
	browser *rod.Browser

	// Browser's user agent.
	browserUserAgent string
}

func New() *Fetcher {
	f := Fetcher{}
	f.initHttpSession()
	if config.AppConfig.Fetcher.EnableHeadless {
		if err := f.initBrowser(); err != nil {
			zap.S().Fatalw("Error in browser initialization", "err", err)
		}
	}
	return &f
}

func (fc *Fetcher) initHttpSession() {
	// TODO(evgenymng): custom DNS resolver?

	// TODO(evgenymng): there might be problems here, needs testing
	zap.S().Debug("Initializing and configuring HTTP client")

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
	fc.httpSession = resty.New().
		SetTimeout(time.Duration(config.AppConfig.Fetcher.Http.Timeout) * time.Second).
		SetHeaders(headers).
		SetRedirectPolicy(resty.FlexibleRedirectPolicy(10)).
		// NOTE(evgenymng): is that correct?
		SetRetryCount(3).
		// NOTE(evgenymng): is that correct?
		SetCloseConnection(true)

	fc.httpSession.SetTransport(transport)
}

func (fc *Fetcher) initBrowser() error {
	// start browser instance with specified parameters
	zap.S().Debugw(
		"Launching a browser instance",
		"show_browser", config.AppConfig.Fetcher.HeadlessConfig.ShowBrowser,
		"exec_path", config.AppConfig.Fetcher.HeadlessConfig.ExecutablePath,
	)
	l, err := launcher.New().
		Bin(config.AppConfig.Fetcher.HeadlessConfig.ExecutablePath).
		NoSandbox(true).
		Headless(config.AppConfig.Fetcher.HeadlessConfig.ShowBrowser).
		Set("disable-setuid-sandbox", "true").
		Launch()
	if err != nil {
		return err
	}

	// connect via the debug URL
	zap.S().Debugw("Attaching to running browser", "debug_url", l)
	fc.browser = rod.New().ControlURL(l)

	zap.S().Debug("Closing any open pages")
	for _, page := range fc.browser.MustPages() {
		page.MustClose()
	}

	// retrieve browser user agent
	page := fc.browser.MustPage("")
	fc.browserUserAgent = page.MustEval(`navigator.userAgent`).String()
	page.MustClose()

	zap.S().
		Debugw("Retrieved browser User-Agent", "user_agent", fc.browserUserAgent)
	return nil
}

func (fc *Fetcher) Close() error {
	if config.AppConfig.Fetcher.EnableHeadless {
		if err := fc.browser.Close(); err != nil {
			return err
		}
	}
	return nil
}
