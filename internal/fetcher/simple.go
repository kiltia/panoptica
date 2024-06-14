package fetcher

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	stderrors "errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"crawler/internal/config"
	"crawler/internal/errors"
	"crawler/internal/fetcher/dlmanager"

	"github.com/go-resty/resty/v2"
	"github.com/temoto/robotstxt"
	"go.uber.org/zap"
)

type SimpleFetcher struct {
	// External HTTP session is used to perform HTTP requests
	// to remote websites.
	httpClient *resty.Client

	// Domain lock manager helps to conduct what's
	// called "ethical crawling".
	lockManager *dlmanager.DomainLockManager

	// Fetcher's context.
	ctx context.Context
}

func NewSimpleFetcher(ctx context.Context) *SimpleFetcher {
	// TODO(evgenymng): custom DNS resolver?

	f := SimpleFetcher{}
	f.ctx = ctx

	zap.S().Debugw("Initializing the domain lock manager")
	f.lockManager = dlmanager.New(ctx)

	zap.S().
		Debugw("Initializing and configuring HTTP client", "params", config.AppConfig.Fetcher.Simple)

	// default headers
	headers := map[string]string{
		"Connection": "keep-alive",
		"Keep-Alive": fmt.Sprintf(
			"timeout=%d, max=%d",
			config.AppConfig.Fetcher.Simple.KeepAliveTimeout,
			config.AppConfig.Fetcher.Simple.MaxConnections,
		),
		"User-Agent": config.AppConfig.Fetcher.Simple.UserAgent,
	}

	// transport settings: connection pooling and keep-alive
	transport := &http.Transport{
		MaxIdleConns: config.AppConfig.Fetcher.Simple.MaxConnections,
		IdleConnTimeout: time.Duration(
			config.AppConfig.Fetcher.Simple.KeepAliveTimeout,
		) * time.Second,
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		TLSHandshakeTimeout: time.Duration(
			config.AppConfig.Fetcher.Simple.HandshakeTimeout,
		) * time.Second,
		DialContext: (&net.Dialer{
			KeepAlive: time.Duration(config.AppConfig.Fetcher.Simple.KeepAliveTimeout) * time.Second,
			Timeout:   time.Duration(config.AppConfig.Fetcher.Simple.HttpTimeout) * time.Second,
		}).DialContext,
	}

	// main HTTP client
	f.httpClient = resty.New().
		SetTimeout(time.Duration(config.AppConfig.Fetcher.Simple.HttpTimeout) * time.Second).
		SetHeaders(headers).
		SetRetryCount(config.AppConfig.Fetcher.Simple.MaxRetries).
		SetCloseConnection(true).
		SetRedirectPolicy(resty.RedirectPolicyFunc(func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		})).
		SetLogger(zap.NewNop().Sugar())

	f.httpClient.SetTransport(transport)
	return &f
}

// Fetches request using regular HTTP client.
func (f *SimpleFetcher) Do(url string) (FetchData, error) {
	zap.S().Debugw("Performing simple HTTP request", "url", url)
	data, err := f.simpleGet(url)
	data.UserAgent = config.AppConfig.Fetcher.Simple.UserAgent
	return data, err
}

// Navigate to the specified URL, follow redirects,
// and get page's content, response status code, or error, if any.
func (f *SimpleFetcher) simpleGet(origUrl string) (FetchData, error) {
	debugInfo := map[string]any{
		"from": "resty",
		"url":  origUrl,
	}

	var redirects []string
	prevUrl := &url.URL{}
	currUrl, err := url.Parse(origUrl)
	if err != nil {
		return FetchData{}, nil
	}

	okCh := make(chan FetchData, 1)
	errCh := make(chan error, 1)
	ctx, cancel := context.WithTimeout(
		f.ctx,
		time.Duration(config.AppConfig.Fetcher.Simple.Timeout)*time.Second,
	)
	defer cancel()

	go func() {
		for i := 0; i < config.AppConfig.Fetcher.Simple.MaxRedirects; i++ {
			debugInfo["url"] = currUrl.String()
			if !currUrl.IsAbs() {
				p := currUrl.Path
				currUrl = prevUrl
				currUrl.Path = p
			}
			currUrlStr := currUrl.String()

			resp, err := f.httpClient.R().SetContext(ctx).Get(currUrlStr)
			if err != nil {
				errCh <- err
				close(errCh)
				return
			}
			redirects = append(redirects, currUrlStr)
			if resp.StatusCode() >= 300 && resp.StatusCode() < 400 {
				prevUrl = currUrl
				currUrl, err = url.Parse(resp.Header().Get("Location"))
				if err != nil {
					errCh <- err
					close(errCh)
					return
				}
				continue
			}

			if !config.AppConfig.Fetcher.Simple.IgnoreRobotsTxt {
				if err = f.handleRobotsTxt(ctx, *currUrl, debugInfo); err != nil {
					errCh <- err
					close(errCh)
					return
				}
			}

			var zeroCert *x509.Certificate
			if resp.RawResponse.TLS != nil {
				if len(resp.RawResponse.TLS.PeerCertificates) > 0 {
					zeroCert = resp.RawResponse.TLS.PeerCertificates[0]
				}
			}

			okCh <- FetchData{
				Content:      resp.String(),
				Headers:      resp.Header(),
				StatusCode:   int16(resp.StatusCode()),
				Certificate:  zeroCert.Raw,
				Redirects:    redirects,
				FinalUrl:     resp.Request.URL,
				ResponseSize: resp.Size(),
			}
			close(okCh)
			return
		}

		errCh <- errors.NewTooManyRedirectsError(debugInfo)
	}()

	select {
	case fd := <-okCh:
		return fd, nil
	case err := <-errCh:
		return FetchData{}, f.handleError(err, debugInfo)
	case <-ctx.Done():
		return FetchData{}, errors.NewSimpleTimeoutError(
			"Simple fetcher operation timed out",
			debugInfo,
			ctx.Err(),
		)
	}
}

// This function tries to find out, if the crawler is banned
// from accessing the [url], and in case it is, returns an error.
func (f *SimpleFetcher) handleRobotsTxt(
	ctx context.Context,
	currUrl url.URL,
	debugInfo map[string]any,
) error {
	robotsUrl := currUrl
	robotsUrl.Path = "/robots.txt"
	resp, err := f.httpClient.R().SetContext(ctx).Get(robotsUrl.String())
	if err != nil {
		return err
	}

	robots, err := robotstxt.FromStatusAndBytes(resp.StatusCode(), resp.Body())
	if err != nil {
		return errors.NewRobotsTxtParseError(debugInfo, err)
	}

	grp := robots.FindGroup(config.AppConfig.Fetcher.Simple.UserAgent)
	if grp == nil {
		return nil
	}

	if !grp.Test(currUrl.Path) {
		zap.S().Debugw(
			"Banned from accessing a URL via robots.txt",
			"url", currUrl.String(),
		)
		return errors.NewDisallowedError(debugInfo)
	}

	if !config.AppConfig.Fetcher.Simple.IgnoreRobotsDelay &&
		grp.CrawlDelay != 0 {
		select {
		case <-f.lockManager.WaitDelay(currUrl.Host, grp.CrawlDelay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return nil
}

// This function tries to convert generic [error] to
// the corresponding [CrawlerError] using error itself
// and optionally a context.
//
// If it fails to convert the error, it simply logs it
// and wraps it into unexpected error.
func (f *SimpleFetcher) handleError(
	err error,
	debugInfo map[string]any,
) *errors.CrawlerError {
	if cerr, ok := err.(*errors.CrawlerError); ok {
		return cerr
	}

	var dnsErr *net.DNSError
	var opErr *net.OpError
	var addrErr *net.AddrError
	var unknownNetErr *net.UnknownNetworkError

	if stderrors.As(err, &dnsErr) {
		return errors.NewDnsError(debugInfo, err)
	} else if stderrors.As(err, &opErr) {
		opFields := debugInfo
		opFields["op"] = opErr.Op
		opFields["net"] = opErr.Net
		opFields["source"] = opErr.Source
		opFields["address"] = opErr.Addr
		return errors.NewNetworkOperationError("", opFields, err)
	} else if stderrors.As(err, &addrErr) {
		addrFields := debugInfo
		addrFields["address"] = addrErr.Addr
		return errors.NewAddressError("", addrFields, err)
	} else if stderrors.As(err, &unknownNetErr) {
		netFields := debugInfo
		netFields["network"] = unknownNetErr
		return errors.NewNetworkError(errors.ErrorCodeUnexpected, "", netFields, err)
	}

	zap.S().Debugw(
		"Unknown error in simple error handling routine",
		"err", err,
		"type", fmt.Sprintf("%T", err),
		"value", fmt.Sprintf("%v", err),
		"debugInfo", debugInfo,
	)
	return errors.NewUnexpectedError(debugInfo, err)
}
