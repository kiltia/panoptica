package fetcher

import (
	"crypto/x509"
	stderrors "errors"
	"fmt"
	"net"

	"crawler/internal/config"
	"crawler/internal/errors"

	"go.uber.org/zap"
)

// Navigate to the specified URL, follow redirects,
// and get page's content, response status code, or error, if any.
func (f *Fetcher) simpleGet(url string) (FetchData, error) {
	var redirects []string
	requestedUrl := url
	for i := 0; i < config.AppConfig.Fetcher.Simple.MaxRedirects; i++ {
		resp, err := f.httpClient.R().Get(requestedUrl)
		if err != nil {
			context := map[string]any{
				"from": "resty",
				"url":  url,
			}
			return FetchData{}, f.handleSimpleError(err, context)
		}
		redirects = append(redirects, requestedUrl)
		if resp.StatusCode() > 300 && resp.StatusCode() < 399 {
			requestedUrl = resp.Header().Get("Location")
			continue
		}

		var zeroCert *x509.Certificate
		if len(resp.RawResponse.TLS.PeerCertificates) > 0 {
			zeroCert = resp.RawResponse.TLS.PeerCertificates[0]
		}

		return FetchData{
			Content:      resp.String(),
			Header:       resp.Header(),
			StatusCode:   int16(resp.StatusCode()),
			Certificate:  zeroCert,
			Redirects:    redirects,
			ResponseSize: resp.Size(),
		}, nil
	}
	return FetchData{}, errors.NewTooManyRedirectsError(map[string]any{
		"from": "simple",
		"url":  url,
	})
}

// This function tries to convert generic [error] to
// the corresponding [CrawlerError] using error itself
// and optionally a context.
//
// If it fails to convert the error, it simply logs it
// and wraps it into unexpected error.
func (f *Fetcher) handleSimpleError(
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
