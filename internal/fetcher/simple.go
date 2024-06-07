package fetcher

import (
	"crypto/tls"
	"crypto/x509"
	stderrors "errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"crawler/internal/config"
	"crawler/internal/errors"

	"github.com/go-resty/resty/v2"
	"go.uber.org/zap"
)

type SimpleFetcher struct {
	// External HTTP session is used to perform HTTP requests
	// to remote websites.
	httpClient *resty.Client
}

func NewSimpleFetcher() *SimpleFetcher {
	// TODO(evgenymng): custom DNS resolver?
	// TODO(evgenymng): there might be problems here, needs testing

	f := SimpleFetcher{}
	zap.S().Debugw("Initializing and configuring HTTP client")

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
			Timeout:   time.Duration(config.AppConfig.Fetcher.Simple.Timeout) * time.Second,
		}).DialContext,
	}

	// main HTTP client
	f.httpClient = resty.New().
		SetTimeout(time.Duration(config.AppConfig.Fetcher.Simple.Timeout) * time.Second).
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
func (f *SimpleFetcher) simpleGet(url string) (FetchData, error) {
	var redirects []string
	context := map[string]any{
		"from": "resty",
		"url":  url,
	}
	currUrl := url
	for i := 0; i < config.AppConfig.Fetcher.Simple.MaxRedirects; i++ {
		context["curr_url"] = currUrl
		resp, err := f.httpClient.R().Get(currUrl)
		if err != nil {
			return FetchData{}, f.handleError(err, context)
		}
		redirects = append(redirects, currUrl)
		if resp.StatusCode() >= 300 && resp.StatusCode() < 400 {
			currUrl = resp.Header().Get("Location")
			// TODO(evgenymng): handle no `Location` header
			continue
		}

		var zeroCert *x509.Certificate
		if resp.RawResponse.TLS != nil {
			if len(resp.RawResponse.TLS.PeerCertificates) > 0 {
				zeroCert = resp.RawResponse.TLS.PeerCertificates[0]
			}
		}

		return FetchData{
			Content:      resp.String(),
			Headers:      resp.Header(),
			StatusCode:   int16(resp.StatusCode()),
			Certificate:  zeroCert,
			Redirects:    redirects,
			ResponseSize: resp.Size(),
		}, nil
	}

	return FetchData{}, errors.NewTooManyRedirectsError(context)
}

// This function tries to convert generic [error] to
// the corresponding [CrawlerError] using error itself
// and optionally a context.
//
// If it fails to convert the error, it simply logs it
// and wraps it into unexpected error.
func (f *SimpleFetcher) handleError(
	err error,
	ctx map[string]any,
) *errors.CrawlerError {
	var dnsErr *net.DNSError
	var opErr *net.OpError
	var addrErr *net.AddrError
	var unknownNetErr *net.UnknownNetworkError

	if stderrors.As(err, &dnsErr) {
		return errors.NewDnsError(ctx, err)
	} else if stderrors.As(err, &opErr) {
		opFields := ctx
		opFields["op"] = opErr.Op
		opFields["net"] = opErr.Net
		opFields["source"] = opErr.Source
		opFields["address"] = opErr.Addr
		return errors.NewNetworkOperationError("", opFields, err)
	} else if stderrors.As(err, &addrErr) {
		addrFields := ctx
		addrFields["address"] = addrErr.Addr
		return errors.NewAddressError("", addrFields, err)
	} else if stderrors.As(err, &unknownNetErr) {
		netFields := ctx
		netFields["network"] = unknownNetErr
		return errors.NewNetworkError(errors.ErrorCodeUnexpected, "", netFields, err)
	}

	zap.S().Debugw(
		"Unknown error in simple error handling routine",
		"err", err,
		"type", fmt.Sprintf("%T", err),
		"value", fmt.Sprintf("%v", err),
		"context", ctx,
	)
	return errors.NewUnexpectedError(ctx, err)
}
