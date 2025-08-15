package models

import (
	"net/http"
	"net/url"
	"time"
)

type CacheEntry[T any] struct {
	Id           string    `json:"cache_key"     bson:"_id,omitempty"`
	LastModified time.Time `json:"last_modified" bson:"last_modified,omitempty"`
	Data         T         `json:"-"             bson:"data,omitempty"`

	// NOTE(evgenymng): This is for the backwards compatibility with
	// the Contact Extractor.
	IsFromCache bool `json:"is_from_cache" bson:"-"`
}

type CachedWebpage struct {
	Url            string      `bson:"url,omitempty"`
	Content        []byte      `bson:"content,omitempty"`
	StatusCode     *int16      `bson:"status_code,omitempty"`
	Certificate    []byte      `bson:"certificate,omitempty"`
	Redirects      []string    `bson:"redirects,omitempty"`
	ResponseSize   *int64      `bson:"response_size,omitempty"`
	ResponseTime   *float64    `bson:"response_time,omitempty"`
	Headers        http.Header `bson:"headers,omitempty"`
	HeadlessUsed   bool        `bson:"headless_used,omitempty"`
	RequestHeaders http.Header `bson:"request_headers,omitempty"`
	UserAgent      string      `bson:"user_agent,omitempty"`
	Encoding       string      `bson:"encoding,omitempty"`
}

type CachedRobots struct {
	Url     *url.URL `bson:"url,omitempty"`
	Content string   `bson:"content,omitempty"`
}
