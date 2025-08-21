// Package cache structure and methods related to cache logic.
//
// Its component may be a part of public API.
package cache

import (
	"net/http"
	"net/url"
	"time"
)

// CacheEntry is a structure that represents a generic cache query result.
type CacheEntry[T any] struct {
	ID           string    `json:"cache_key"     bson:"_id,omitempty"`
	LastModified time.Time `json:"last_modified" bson:"last_modified,omitempty"`
	Data         T         `json:"-"             bson:"data,omitempty"`

	// NOTE(evgenymng): This is for the backwards compatibility with
	// the Contact Extractor.
	IsFromCache bool `json:"is_from_cache" bson:"-"`
}

// CachedWebpage is a structure that represents a cached webpage and is used
// as generic parameter for CacheEntry.
type CachedWebpage struct {
	URL            string      `bson:"url,omitempty"`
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

// CachedRobots is a structure that represents a cached robots.txt and is used
// as generic parameter for CacheEntry.
type CachedRobots struct {
	URL     *url.URL `bson:"url,omitempty"`
	Content string   `bson:"content,omitempty"`
}
