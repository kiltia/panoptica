package fetcher

import (
	"net/http"

	"crawler/internal/fetcher/cache"
)

// Represents data that has been gathered as a result
// of the fetching process.
type FetchData struct {
	Cache          *cache.CacheEntry[cache.WebpageData]
	Content        string
	StatusCode     int16
	Certificate    []byte
	Redirects      []string
	FinalUrl       string
	ResponseSize   int64
	ResponseTime   float64
	Headers        http.Header
	HeadlessUsed   bool
	RequestHeaders http.Header
	Encoding       string
	UserAgent      string
	RobotsTxt      *string
}

func FromCache(data cache.WebpageData) (fd FetchData) {
	fd.FinalUrl = data.Url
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

func (fd FetchData) ToCache() cache.WebpageData {
	return cache.WebpageData{
		Url:            fd.FinalUrl,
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
