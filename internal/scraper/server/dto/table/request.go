package table

import (
	"crawler/internal/scraper/fetcher"

	"github.com/gin-gonic/gin"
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

func (r *TableRequest) FromContext(
	c *gin.Context,
) (err error) {
	if err = c.ShouldBindQuery(&r); err != nil {
		return err
	}
	if r.HeadlessStrategy == fetcher.HeadlessStrategyRandom {
		if r.HeadlessRandomPercent == 0 {
			r.HeadlessRandomPercent = 50
		}
	}
	return err
}

func (r TableRequest) FormOptions(
	traceId string,
) fetcher.FetchOptions {
	return fetcher.FetchOptions{
		Url:                   r.Url,
		Strat:                 r.HeadlessStrategy,
		HeadlessRandomPercent: r.HeadlessRandomPercent,
		ForceRefresh:          r.ForceRefresh,
		SkipRobotsCheck:       r.SkipRobotsCheck,
		TraceId:               traceId,
	}
}
