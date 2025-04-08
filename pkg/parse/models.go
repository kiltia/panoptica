package parse

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"crawler/pkg/util"
	"github.com/gin-gonic/gin"
)

type HeadlessStrategy string

const (
	HeadlessStrategyFalse  HeadlessStrategy = "false"
	HeadlessStrategyTrue   HeadlessStrategy = "true"
	HeadlessStrategySmart  HeadlessStrategy = "smart"
	HeadlessStrategyRandom HeadlessStrategy = "random"
)

type ContentParserType string

const (
	ContentParserHtml ContentParserType = "html"
)

func (r *ParseRequest) FromContext(
	c *gin.Context,
) (err error) {
	if err = c.ShouldBindQuery(&r); err != nil {
		return err
	}
	if r.Parser == "" {
		r.Parser = ContentParserHtml
	}
	if r.HeadlessStrategy == HeadlessStrategyRandom {
		if r.HeadlessRandomPercent == 0 {
			r.HeadlessRandomPercent = 50
		}
	}
	return err
}

type ParseRequest struct {
	Url string `form:"url" binding:"required" json:"url"`

	// Don't return full response, only listed fields.
	Fields []string `form:"field" json:"field,omitempty"`

	// Parser type.
	Parser ContentParserType `form:"parser" json:"parser,omitzero" enums:"html"`

	// NOTE(evgenymng): This is for the backwards compatibility with
	// the Contact Extractor.
	Tag string `form:"-" json:"tag,omitempty"`

	// Headless browser mode (false, true, smart, random).
	HeadlessStrategy HeadlessStrategy `form:"headless_browser" binding:"omitempty,oneof=false true smart random" json:"headless_browser,omitzero" enums:"false,true,smart,random"`

	// The probability of headless kicking in, in the random mode.
	HeadlessRandomPercent int `form:"headless_random_percent" binding:"min=0,max=100" json:"headless_random_percent,omitzero" minimum:"0" maximum:"100"`

	// Retry timeouts (with headless, then with fake user-agent).
	SmartRetries bool `form:"smart_retries" json:"smart_retries,omitzero"`

	// Force skip robots.txt check.
	SkipRobotsCheck bool `form:"skip_robots_check" json:"skip_robots_check,omitzero"`

	// Masquerade as a regular browser client, not as "orbbot".
	// Only for headless mode, debug purposes only.
	FakeUserAgent bool `form:"fake_user_agent" json:"fake_user_agent,omitzero"`

	// Don't try to download page if it's not already in the cache.
	ReadOnly bool `form:"read_only" json:"read_only,omitzero"`

	// Add debug information to json response.
	Debug bool `form:"debug" json:"debug,omitzero"`

	// Refresh cached version; works with tag (rewrites cached version with
	// the one got from the ms).
	ForceRefresh bool `form:"force_refresh" json:"force_refresh,omitzero"`

	// Sleep this number of seconds after completing query,
	// debug purposes only.
	DebugSleep int `form:"debug_sleep" binding:"min=0,max=100" json:"debug_sleep,omitzero" minimum:"0" maximum:"100"`
}

type CrawledUrl struct {
	Original   string        `json:"original"`
	FinalUrl   string        `json:"url"`
	Type       string        `json:"type"`
	TagName    string        `json:"tag_name"`
	AnchorText *string       `json:"anchor_text"`
	Attributes AttributeInfo `json:"attributes"`
	PathText   string        `json:"-"`
}

type AttributeInfo struct {
	Rel      *string `json:"rel"`
	HrefLang *string `json:"hreflang"`
	Title    *string `json:"title"`
	Type     *string `json:"type"`
	Alt      *string `json:"alt"`
	Sizes    *string `json:"sizes"`
}

type Urls []CrawledUrl

type PartialParsed struct {
	Urls Urls `json:"urls"`
}

func (cu *CrawledUrl) isSubdomainOfDomain(hostUrl string) bool {
	hostURL, _ := url.Parse(hostUrl)
	finalURL, _ := url.Parse(cu.FinalUrl)
	partsTarget := strings.Split(finalURL.Hostname(), ".")
	partsDomain := strings.Split(hostURL.Hostname(), ".")
	if len(partsDomain) > len(partsTarget) {
		return false
	}
	for i := range partsDomain {
		if partsDomain[len(partsDomain)-1-i] != partsTarget[len(partsTarget)-1-i] {
			return false
		}
	}
	return true
}

func (cu *CrawledUrl) IsUseful(hostUrl string) bool {
	finalURL, _ := url.Parse(cu.FinalUrl)
	return finalURL.Hostname() != "" && cu.isSubdomainOfDomain(hostUrl) &&
		cu.Type == "href" &&
		!util.Contains(util.IgnoredExtensions, cu.Original)
}

func getPathText(finalUrl string) string {
	parsedURL, _ := url.Parse(finalUrl)
	urlString := fmt.Sprintf(
		"%s %s %s",
		parsedURL.Path,
		parsedURL.RawQuery,
		parsedURL.Fragment,
	)

	nonWordCharRegex := regexp.MustCompile(`[\W_]+`)
	urlString = nonWordCharRegex.ReplaceAllString(urlString, " ")

	spaceRegex := regexp.MustCompile(`\s+`)
	urlString = spaceRegex.ReplaceAllString(urlString, " ")

	urlString = strings.TrimSpace(urlString)

	return urlString
}

func (cu *CrawledUrl) AsDiscovererInput() (string, string) {
	anchorText := ""
	if cu.AnchorText != nil {
		anchorText = *cu.AnchorText
	}
	return anchorText, getPathText(cu.FinalUrl)
}

type CrawlerError struct {
	Type         string         `json:"error_type"`
	Code         string         `json:"code"`
	Reason       string         `json:"reason"`
	DebugInfo    map[string]any `json:"context"` // NOTE(evgenymng): subject to change
	ErrorRepr    string         `json:"error_repr"`
	NeedHeadless bool           `json:"need_headless"`
	Retryable    bool           `json:"-"`
	Inner        []error        `json:"-"`
}

type PartialError struct {
	NeedHeadless bool `json:"need_headless"`
}

type PartialParseBody struct {
	Parsed      PartialParsed `json:"parsed"`
	OriginalUrl string        `json:"original_url"`
	Error       PartialError  `json:"error"`
	FinalUrl    string        `json:"final_url"`
	Status      int           `json:"status"`
}

func (r *PartialParseBody) GetCrawledUrls() []string {
	var urls []string
	for _, url := range r.Parsed.Urls {
		urls = append(urls, url.FinalUrl)
	}
	return urls
}

func (r *ParseRequest) ToQueryParams() (map[string]string, error) {
	data, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}

	var converted map[string]any
	err = json.Unmarshal(data, &converted)

	result := make(map[string]string)
	for k, v := range converted {
		result[k] = fmt.Sprintf("%v", v)
	}
	return result, err
}

type CrawlerResponseBody map[string]any

type CrawlerResponse struct {
	RawBody     CrawlerResponseBody
	PartialBody PartialParseBody
}
