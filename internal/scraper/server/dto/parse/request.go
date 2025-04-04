package parse

import (
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/parser"

	"github.com/gin-gonic/gin"
)

// The query parameters, which are sent to the Crawler when
// performing full parse request.
type ParseRequest struct {
	Url string `form:"url" binding:"required" json:"url"`

	// Add debug information to json response.
	Debug bool `form:"debug" json:"debug"`

	// Refresh cached version; works with tag (rewrites cached version with
	// the one got from the ms).
	ForceRefresh bool `form:"force_refresh" json:"force_refresh"`

	// Don't return full response, only listed fields.
	Fields []string `form:"field" json:"field"` // TODO(evgenymng): implement

	// Don't try to download page if it's not already in the cache.
	ReadOnly bool `form:"read_only" json:"read_only"`

	// Parser type.
	Parser parser.ContentParserType `form:"parser" json:"parser" enums:"html"`

	// NOTE(evgenymng): This is for the backwards compatibility with
	// the Contact Extractor.
	Tag string `form:"-" json:"tag"`

	// Headless browser mode (false, true, smart, random).
	HeadlessStrategy fetcher.HeadlessStrategy `form:"headless_browser" json:"headless_browser" enums:"false,true,smart,random"`

	// Useful urls threshold for smart headless mode.
	// ModelThreshold float64 `form:"model_threshold" binding:"omitempty,min=0,max=1" json:"model_threshold"`

	// The probability of headless kicking in, in the random mode.
	HeadlessRandomPercent int `form:"headless_random_percent" binding:"omitempty,min=0,max=100" json:"headless_random_percent" minimum:"0" maximum:"100"`

	// Retry timeouts (with headless, then with fake user-agent).
	SmartRetries bool `form:"smart_retries" json:"smart_retries"` // TODO(evgenymng): implement

	// Force skip robots.txt check.
	SkipRobotsCheck bool `form:"skip_robots_check" json:"skip_robots_check"`

	// Masquerade as a regular browser client, not as "orbbot".
	// Only for headless mode, debug purposes only.
	FakeUserAgent bool `form:"fake_user_agent" json:"fake_user_agent"` // NOTE(evgenymng): implement

	// Sleep this number of seconds after completing query,
	// debug purposes only.
	DebugSleep *int `form:"debug_sleep" binding:"omitempty,min=0,max=100" json:"debug_sleep" minimum:"0" maximum:"100"` // TODO(evgenymng): implement?
}

func (r ParseRequest) FormOptions(
	traceId string,
) fetcher.FetchOptions {
	return fetcher.FetchOptions{
		Url:                   r.Url,
		Strat:                 r.HeadlessStrategy,
		HeadlessRandomPercent: r.HeadlessRandomPercent,
		ForceRefresh:          r.ForceRefresh,
		UrlParser:             r.Parser,
		SkipRobotsCheck:       r.SkipRobotsCheck,
		TraceId:               traceId,
	}
}

func (r *ParseRequest) FromContext(
	c *gin.Context,
) (err error) {
	if err = c.ShouldBindQuery(&r); err != nil {
		return err
	}
	if r.Parser == "" {
		r.Parser = parser.ContentParserHtml
	}
	if r.HeadlessStrategy == fetcher.HeadlessStrategyRandom {
		if r.HeadlessRandomPercent == 0 {
			r.HeadlessRandomPercent = 50
		}
	}
	return err
}
