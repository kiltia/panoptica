package dto

import (
	"crawler/internal/errors"
	"crawler/internal/fetcher"
	"crawler/internal/fetcher/cache"
	"crawler/internal/parser/contparser/tableparser"
)

type TableRequest struct {
	Url string `form:"url" binding:"required" json:"url"`

	// Try to get the page version with this tag; if none found, get fresh
	// page version from ms (and cache it with this tag). Should be used
	// with [service] and [mode] parameters.
	Tag string `form:"tag" json:"tag"`

	// Refresh cached version; works with tag (rewrites cached version with
	// the one got from the ms).
	ForceRefresh bool `form:"force_refresh" json:"force_refresh"`

	// Don't try to download page if it's not already in the cache.
	ReadOnly bool `form:"read_only" json:"read_only"`

	// Headless browser mode (false, true, smart, random).
	HeadlessStrategy fetcher.HeadlessStrategy `form:"headless_browser" json:"headless_browser"`

	// The probability of headless kicking in, in the random mode.
	HeadlessRandomPercent int `form:"headless_random_percent" binding:"omitempty,min=0,max=100" json:"headless_random_percent"`

	// Force skip robots.txt check.
	SkipRobotsCheck bool `form:"skip_robots_check" json:"skip_robots_check"`

	// HTML class names to match found &lt;table&gt; elements against.
	// Matches all class names if none supplied.
	ClassNames []string `form:"class" json:"class"`

	// Unwrap links from &lt;a&gt; and similar elements, or just extract
	// their text.
	UnwrapLinks bool `form:"unwrap_links" json:"unwrap_links"`
}

type TableResponse struct {
	OriginalUrl      string                               `json:"original_url"`
	Request          TableRequest                         `json:"request"`
	Cache            *cache.CacheEntry[cache.WebpageData] `json:"cache"`
	FinalUrl         string                               `json:"final_url"`
	RedirectChain    []string                             `json:"redirect_chain"`
	Status           int16                                `json:"status"`
	ResponseSize     int64                                `json:"response_size"`
	ResponseTime     float64                              `json:"response_time"`
	Headers          map[string]string                    `json:"headers"`
	RequestHeaders   map[string]string                    `json:"request_headers"`
	Encoding         string                               `json:"encoding"`
	HeadlessUsed     bool                                 `json:"headless_used"`
	RequestUserAgent string                               `json:"request_user_agent"`
	Parsed           []tableparser.ParsedTable            `json:"parsed"`
	Error            *errors.CrawlerError                 `json:"error"`
	TriedUrlOptions  []string                             `json:"tried_url_options"`
}
