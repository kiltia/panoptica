package cache

import "time"

type CacheResponse struct {
	IsFromCache  bool              `json:"is_from_cache"`
	LastModified time.Time         `json:"last_modified"`
	Expiration   string            `json:"-"`
	Expires      bool              `json:"expires"`
	Data         map[string]string `json:"-"`
	CacheKey     string            `json:"cache_key"`
}
