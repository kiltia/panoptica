package models

import (
	"net/http"
)

// Represents data that has been gathered as a result
// of the fetching process.
type FetcherResult struct {
	Cache          *CacheEntry[CachedWebpage]
	Content        string
	StatusCode     int16
	Certificate    []byte
	Redirects      []string
	Url            string
	ResponseSize   int64
	ResponseTime   float64
	Headers        http.Header
	HeadlessUsed   bool
	RequestHeaders http.Header
	Encoding       string
	UserAgent      string
	RobotsTxt      *string
}

func (fd *FetcherResult) CanBeParsed() bool {
	return fd.StatusCode != 0
}
func FetcherResultFromCached(data CachedWebpage) FetcherResult {
	return FetcherResult{
		Url:            data.Url,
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
	}
}

func (fd FetcherResult) ToCached() CachedWebpage {
	return CachedWebpage{
		Url:            fd.Url,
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
