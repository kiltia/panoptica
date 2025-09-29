// Package scraper contains internal structs and methods related to Scraper.
package scraper

import (
	"context"
	"net/http"
	"net/url"

	"crawler/pkg/cache"
	"crawler/pkg/cert"
	"crawler/pkg/scraper"

	"resty.dev/v3"
)

type PageFetcher interface {
	Do(
		ctx context.Context,
		url *url.URL,
		opts scraper.FetchOptions,
	) (scraper.FetchResult, error)
	Close()
}

type ParserResult struct {
	HTMLData        scraper.HTMLData
	CertificateInfo *cert.CertificateInfo
}

type TableParseData struct {
	ParsedTables []scraper.ParsedTable
}

// Represents data that has been gathered as a result
// of the fetching process.
type FetchResult struct {
	Cache          *cache.CacheEntry[cache.CachedWebpage]
	Content        *string `validate:"required"`
	StatusCode     int16   `validate:"required"`
	Certificate    []byte
	Redirects      []string    `validate:"required"`
	URL            string      `validate:"required"`
	ResponseSize   *int64      `validate:"required"`
	ResponseTime   *float64    `validate:"required"`
	Headers        http.Header `validate:"required"`
	HeadlessUsed   bool
	RequestHeaders http.Header `validate:"required"`
	Encoding       string      `validate:"required"`
	UserAgent      string      `validate:"required"`
}

func (fd *FetchResult) CanBeParsed() bool {
	return fd.StatusCode != 0
}

func FetchResultFromCache(
	cacheEntry *cache.CacheEntry[cache.CachedWebpage],
) FetchResult {
	data := cacheEntry.Data
	c := string(data.Content)
	return FetchResult{
		URL:            data.URL,
		Content:        &c,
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

func FetchResultFromResp(
	resp *resty.Response,
) FetchResult {
	var certData []byte
	if resp.RawResponse.TLS != nil &&
		len(resp.RawResponse.TLS.PeerCertificates) > 0 {
		certData = resp.RawResponse.TLS.PeerCertificates[0].Raw
	}

	status := int16(resp.StatusCode())
	size := resp.Size()
	time := resp.Duration().Seconds()
	content := resp.String()

	return FetchResult{
		Headers:        resp.Header(),
		StatusCode:     status,
		URL:            resp.Request.URL,
		ResponseSize:   &size,
		ResponseTime:   &time,
		Content:        &content,
		Certificate:    certData,
		RequestHeaders: resp.Request.Header,
		Encoding:       resp.Header().Get("Content-Encoding"),
		UserAgent:      resp.Header().Get("User-Agent"),
	}
}

func (fd FetchResult) ToCached() cache.CachedWebpage {
	c := []byte(*fd.Content)
	return cache.CachedWebpage{
		URL:            fd.URL,
		Content:        c,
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
