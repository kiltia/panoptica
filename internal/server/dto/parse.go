package dto

import (
	"time"

	"crawler/internal/parser/certparser"
	"crawler/internal/parser/contparser"
)

// The query parameters, which are sent to the Crawler.
type CrawlerRequest struct {
	ApiKey string `form:"api_key" binding:"required"`
	Url    string `form:"url"     binding:"required"`

	// Add debug information to json response.
	Debug bool `form:"debug"`

	// Set rotation mode (rotate or keep). Default is rotate.
	// Mode string `form:"tag"` // NOTE(evgenymng): prob not used

	// Try to get the page version with this tag; if none found, get fresh
	// page version from ms (and cache it with this tag). Should be used
	// with [service] and [mode] parameters.
	Tag *string `form:"tag"`

	// Case-insensitive alias for the service making a query.
	// Should be used with [tag], otherwise ignored.
	Service *string `form:"service"`

	// Refresh cached version; works with tag (rewrites cached version with
	// the one got from the ms).
	ForceRefresh bool `form:"force_refresh"`

	// Don't return full response, only listed fields.
	Fields *[]string `form:"field"` // TODO(evgenymng): implement

	// Don't try to download page if it's not already in the cache.
	ReadOnly bool `form:"read_only"`

	// Parser (selectolax or lxml).
	// Parser string `form:"parser"` // NOTE(evgenymng): prob don't need this

	// Headless browser mode (false, true, smart, random).
	HeadlessBrowser HeadlessStrategy `form:"headless_browser"` // TODO(evgenymng): as enum

	// Useful urls threshold for smart headless mode.
	// ModelThreshold float64 `form:"model_threshold" binding:"omitempty,min=0,max=1"`

	// The probability of headless kicking in, in the random mode.
	HeadlessRandomPercent int `form:"headless_random_percent" binding:"omitempty,min=0,max=100"`

	// Retry timeouts (with headless, then with fake user-agent).
	SmartRetries bool `form:"smart_retries"`

	// Force skip robots.txt check.
	SkipRobotsCheck bool `form:"skip_robots_check"`

	// Masquerade as a regular browser client, not as "orbbot".
	// Only for headless mode, debug purposes only.
	FakeUserAgent bool `form:"fake_user_agent"` // NOTE(evgenymng): should make this for any mode

	// Sleep this number of seconds after completing query,
	// debug purposes only.
	DebugSleep *int `form:"debug_sleep" binding:"omitempty,min=0,max=100"`
}

// Information about the cache usage.
type CacheInfo struct {
	IsFromCache  bool       `json:"is_from_cache"`
	LastModified *time.Time `json:"last_modified"`
	Expires      *time.Time `json:"expires"`
}

// TODO(evgenymng): as int8
type HeadlessStrategy string

const (
	HeadlessStrategyFalse  HeadlessStrategy = "false"
	HeadlessStrategyTrue   HeadlessStrategy = "true"
	HeadlessStrategySmart  HeadlessStrategy = "smart"
	HeadlessStrategyRandom HeadlessStrategy = "random"
)

// The main Crawler response that a client should expect to get from it.
type CrawlerResponse struct {
	OriginalUrl string `json:"original_url"`
	// Request     CrawlerRequest `json:"request"` // NOTE(evgenymng): Let's not do that
	Cache            CacheInfo                    `json:"cache"`
	Parser           contparser.ContentParserType `json:"parser"`
	FinalUrl         string                       `json:"final_url"`
	RedirectChain    []string                     `json:"redirect_chain"`
	Status           int16                        `json:"status"`
	ResponseSize     int                          `json:"response_size"`
	Headers          map[string]string            `json:"headers"`
	Encoding         *string                      `json:"encoding"`
	Certificate      *certparser.CertificateInfo  `json:"certificate"`
	HeadlessUsed     bool                         `json:"headless_used"`
	RequestUserAgent string                       `json:"request_user_agent"`
	Parsed           contparser.ParsedData        `json:"parsed"`
	TriedUrlOptions  []string                     `json:"tried_url_options"`
}

// Additional information sent on error.
type ErrorInfo struct {
	ErrorType string         `json:"error_type"`
	Code      string         `json:"timed_out"`
	Reason    string         `json:"reason"`
	ErrorRepr *string        `json:"error_repr"`
	Context   map[string]any `json:"context"` // NOTE(evgenymng): not sure about the type
}
