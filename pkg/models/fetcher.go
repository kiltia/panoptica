package models

import (
	"net/http"

	"resty.dev/v3"
)

// Represents data that has been gathered as a result
// of the fetching process.
type FetcherResult struct {
	Cache          *CacheEntry[CachedWebpage]
	Content        string      `validate:"required"`
	StatusCode     *int16      `validate:"required"`
	Certificate    []byte      `validate:"required"`
	Redirects      []string    `validate:"required"`
	URL            string      `validate:"required"`
	ResponseSize   *int64      `validate:"required"`
	ResponseTime   *float64    `validate:"required"`
	Headers        http.Header `validate:"required"`
	HeadlessUsed   bool
	RequestHeaders http.Header `validate:"required"`
	Encoding       string      `validate:"required"`
	UserAgent      string      `validate:"required"`
	RobotsTxt      *string
}

func (fd *FetcherResult) CanBeParsed() bool {
	return fd.StatusCode != nil && *fd.StatusCode != 0
}

func FetcherResultFromCached(
	cacheEntry *CacheEntry[CachedWebpage],
) FetcherResult {
	data := cacheEntry.Data
	return FetcherResult{
		URL:            data.Url,
		Content:        string(data.Content),
		StatusCode:     data.StatusCode,
		Certificate:    data.Certificate,
		Redirects:      data.Redirects,
		ResponseSize:   data.ResponseSize,
		ResponseTime:   data.ResponseTime,
		Headers:        data.Headers,
		HeadlessUsed:   data.HeadlessUsed,
		RequestHeaders: data.RequestHeaders,
		Encoding:       data.Encoding,
		UserAgent:      data.UserAgent,
		Cache:          cacheEntry,
	}
}

func FetcherResultFromResponse(
	resp *resty.Response,
) FetcherResult {
	var certData []byte
	if resp.RawResponse.TLS != nil &&
		len(resp.RawResponse.TLS.PeerCertificates) > 0 {
		certData = resp.RawResponse.TLS.PeerCertificates[0].Raw
	}

	status := int16(resp.StatusCode())
	size := resp.Size()
	time := resp.Duration().Seconds()

	return FetcherResult{
		Headers:        resp.Header(),
		StatusCode:     &status,
		URL:            resp.Request.URL,
		ResponseSize:   &size,
		ResponseTime:   &time,
		Content:        resp.String(),
		Certificate:    certData,
		RequestHeaders: resp.Request.Header,
		Encoding:       resp.Header().Get("Content-Encoding"),
		UserAgent:      resp.Header().Get("User-Agent"),
	}
}

func (fd FetcherResult) ToCached() CachedWebpage {
	return CachedWebpage{
		Url:            fd.URL,
		Content:        []byte(fd.Content),
		StatusCode:     fd.StatusCode,
		Certificate:    fd.Certificate,
		Redirects:      fd.Redirects,
		ResponseSize:   fd.ResponseSize,
		ResponseTime:   fd.ResponseTime,
		Headers:        fd.Headers,
		HeadlessUsed:   fd.HeadlessUsed,
		RequestHeaders: fd.RequestHeaders,
		UserAgent:      fd.UserAgent,
		Encoding:       fd.Encoding,
	}
}
