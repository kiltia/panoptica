package client

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"crawler/internal/cache/storage"
	"crawler/internal/config"

	"github.com/go-resty/resty/v2"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	log "github.com/sirupsen/logrus"
)

type CrawlerClient struct {
	cacheClient       *storage.StorageClient
	discoverer        any // TODO(evgenymng)
	domainLockManager any // TODO(evgenymng)
	httpSession       *resty.Client

	// Internal HTTP session is used to pass the request
	// down to headless Crawler.
	internalHttpSession *resty.Client

	// The context the browser runs under.
	ctx    context.Context
	cancel context.CancelFunc

	browser         *rod.Browser
	browserPid      any // TODO(evgenymng): probably don't need this
	browserEndpoint any // TODO(evgenymng)

	// Browser's user agent.
	browserUserAgent string
}

func (cc *CrawlerClient) InitHttpSession() {
	// TODO(evgenymng): custom DNS resolver?

	// TODO(evgenymng): there might be problems here, needs testing
	log.Debugln("Initializing and configuring HTTP client")

	// default headers
	headers := map[string]string{
		"Connection": "keep-alive",
		"Keep-Alive": fmt.Sprintf(
			"timeout=%d, max=%d",
			config.AppConfig.Crawler.Http.KeepAliveTimeout,
			config.AppConfig.Crawler.Http.MaxConnections,
		),
		"User-Agent": config.AppConfig.Crawler.Http.UserAgent,
	}

	// transport settings: connection pooling and keep-alive
	transport := &http.Transport{
		MaxIdleConns: config.AppConfig.Crawler.Http.MaxConnections,
		IdleConnTimeout: time.Duration(
			config.AppConfig.Crawler.Http.KeepAliveTimeout,
		) * time.Second,
		TLSHandshakeTimeout: time.Duration(
			config.AppConfig.Crawler.Http.HandshakeTimeout,
		) * time.Second,
		DialContext: (&net.Dialer{
			KeepAlive: time.Duration(config.AppConfig.Crawler.Http.KeepAliveTimeout) * time.Second,
			Timeout:   time.Duration(config.AppConfig.Crawler.Http.Timeout) * time.Second,
		}).DialContext,
	}

	// main HTTP client
	cc.httpSession = resty.New().
		SetTimeout(time.Duration(config.AppConfig.Crawler.Http.Timeout) * time.Second).
		SetHeaders(headers).
		SetRedirectPolicy(resty.FlexibleRedirectPolicy(10)).
		// NOTE(evgenymng): is that correct?
		SetRetryCount(3).
		// NOTE(evgenymng): is that correct?
		SetCloseConnection(true)

	cc.httpSession.SetTransport(transport)

	if !config.AppConfig.Crawler.Headless {
		// TODO(evgenymng): maybe we need a separate configuration?
		// configure internal HTTP session
		log.Debugln("Initializing and configuring internal HTTP client")
		cc.internalHttpSession = resty.New().
			SetTimeout(
				time.Duration(config.AppConfig.Crawler.Http.Timeout*
					config.AppConfig.Crawler.Http.MaxRetries)*
					time.Second +
					5*time.Second,
			).
			SetHeaders(headers).
			SetRedirectPolicy(resty.FlexibleRedirectPolicy(10)).
			SetRetryCount(3).
			SetCloseConnection(true)

		cc.internalHttpSession.SetTransport(transport)
	}
}

func (cc *CrawlerClient) InitBrowser() error {
	// start browser instance with specified parameters
	log.WithFields(log.Fields{
		"show_browser": config.AppConfig.Crawler.HeadlessConfig.ShowBrowser,
		"exec_path":    config.AppConfig.Crawler.HeadlessConfig.ExecutablePath,
	}).Debugln("Launching a browser instance")
	l, err := launcher.New().
		Bin(config.AppConfig.Crawler.HeadlessConfig.ExecutablePath).
		NoSandbox(true).
		Headless(config.AppConfig.Crawler.HeadlessConfig.ShowBrowser).
		Set("disable-setuid-sandbox", "true").
		Launch()
	if err != nil {
		return err
	}

	// connect via the debug URL
	log.WithField("debug_url", l).Debugln("Attaching to running browser")
	cc.browser = rod.New().ControlURL(l)

	log.Debugln("Closing any open pages")
	for _, page := range cc.browser.MustPages() {
		page.MustClose()
	}

	// retrieve browser user agent
	page := cc.browser.MustPage("")
	cc.browserUserAgent = page.MustEval(`navigator.userAgent`).String()
	page.MustClose()

	log.WithField("user_agent", cc.browserUserAgent).
		Debugln("Retrieved browser User-Agent")
	return nil
}

func (cc *CrawlerClient) Close() error {
	// NOTE(evgenymng): there is no need to "close" the HTTP client
	if config.AppConfig.Crawler.Headless {
		err := cc.browser.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
