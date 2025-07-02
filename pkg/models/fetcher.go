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

func FetcherResultFromCached(data CachedWebpage) (fd FetcherResult) {
	fd.Url = data.Url
	fd.Content = string(data.Content)
	fd.StatusCode = data.StatusCode
	fd.Redirects = data.Redirects
	fd.ResponseSize = data.ResponseSize
	fd.ResponseTime = data.ResponseTime
	fd.UserAgent = data.UserAgent
	fd.Encoding = data.Encoding
	fd.Certificate = data.Certificate
	fd.HeadlessUsed = data.HeadlessUsed
	fd.Headers = data.Headers
	fd.RequestHeaders = data.RequestHeaders
	return fd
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
