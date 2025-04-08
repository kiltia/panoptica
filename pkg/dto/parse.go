package dto

import (
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"strings"

	"crawler/pkg/enum"
	"crawler/pkg/errors"
	"crawler/pkg/util"

	"github.com/gin-gonic/gin"
)

type ParseRequest struct {
	Url string `form:"url" binding:"required" json:"url"`

	// Don't return full response, only listed fields.
	Fields []string `form:"field" json:"field,omitempty"`

	// Parser type.
	Parser enum.ContentParserType `form:"parser" json:"parser,omitzero" enums:"html"`

	// NOTE(evgenymng): This is for the backwards compatibility with
	// the Contact Extractor.
	Tag string `form:"-" json:"tag,omitempty"`

	// Headless browser mode (false, true, smart, random).
	HeadlessStrategy enum.HeadlessStrategy `form:"headless_browser" binding:"omitempty,oneof=false true smart random" json:"headless_browser,omitzero" enums:"false,true,smart,random"`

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

	// Sleep for a given amount of seconds before returning the response.
	// Useful for debugging.
	DebugSleep int `form:"debug_sleep" binding:"omitempty,min=0,max=120" json:"debug_sleep,omitzero" minimum:"0" maximum:"120"`
}

func (r *ParseRequest) FromContext(
	c *gin.Context,
) (err error) {
	if err = c.ShouldBindQuery(&r); err != nil {
		return err
	}
	if r.Parser == "" {
		r.Parser = enum.ContentParserHtml
	}
	if r.HeadlessStrategy == enum.HeadlessStrategyRandom {
		if r.HeadlessRandomPercent == 0 {
			r.HeadlessRandomPercent = 50
		}
	}
	return err
}

// The Scraper response which is returned after the full parse request.
type ParseResponse struct {
	OriginalUrl      string                    `json:"original_url"`
	Request          ParseRequest              `json:"request"`
	Cache            CacheEntry[CachedWebpage] `json:"cache"`
	Parser           enum.ContentParserType    `json:"parser"`
	FinalUrl         string                    `json:"final_url"`
	RedirectChain    []string                  `json:"redirect_chain"`
	Status           int16                     `json:"status"`
	ResponseSize     int64                     `json:"response_size"`
	ResponseTime     float64                   `json:"response_time"`
	Headers          map[string]string         `json:"headers"`
	RequestHeaders   map[string]string         `json:"request_headers"`
	Encoding         string                    `json:"encoding"`
	Certificate      *CertificateInfo          `json:"certificate"`
	HeadlessUsed     bool                      `json:"headless_used"`
	RequestUserAgent string                    `json:"request_user_agent"`
	Parsed           HtmlData                  `json:"parsed"`
	Error            *errors.CrawlerError      `json:"error"`
	TriedUrlOptions  []string                  `json:"tried_url_options"`
	RobotsTxt        *string                   `json:"-"`
}

func (resp *ParseResponse) AddRequestData(
	request *ParseRequest,
) {
	resp.Request = *request
	resp.OriginalUrl = request.Url
	resp.Parser = request.Parser
}

func (resp *ParseResponse) AddParsedData(
	data *ParserResult,
) {
	resp.Certificate = data.CertificateInfo
	resp.Parsed = data.HtmlData
}

func (resp *ParseResponse) AddFetchedData(
	opts []string,
	data *FetcherResult,
) {
	resp.TriedUrlOptions = opts
	resp.FinalUrl = data.Url
	resp.RedirectChain = data.Redirects
	resp.Status = data.StatusCode
	resp.HeadlessUsed = data.HeadlessUsed
	resp.RequestUserAgent = data.UserAgent
	resp.ResponseSize = data.ResponseSize
	resp.ResponseTime = data.ResponseTime
	resp.RobotsTxt = data.RobotsTxt
	resp.Encoding = data.Encoding
	if data.Cache != nil {
		resp.Cache = *data.Cache
		resp.Cache.IsFromCache = true
	}

	resp.Headers = map[string]string{}
	for name := range data.Headers {
		resp.Headers[name] = data.Headers.Get(name)
	}
	resp.RequestHeaders = map[string]string{}
	for name := range data.RequestHeaders {
		resp.RequestHeaders[name] = data.RequestHeaders.Get(name)
	}
}

func (resp ParseResponse) MarshalJSON() ([]byte, error) {
	output := make(map[string]any)
	fields := resp.Request.Fields

	val := reflect.ValueOf(resp)
	typ := val.Type()
	for i := range val.NumField() {
		field := typ.Field(i)
		jsonTag := field.Tag.Get("json")
		if jsonTag == "-" {
			continue
		}
		if jsonTag == "parsed" {
			parsedOutput := make(map[string]any)
			parsedVal := reflect.ValueOf(resp.Parsed)
			parsedType := parsedVal.Type()
			for j := range parsedVal.NumField() {
				parsedField := parsedType.Field(j)
				parsedJsonTag := parsedField.Tag.Get("json")
				if parsedJsonTag == "-" ||
					(!util.Contains(fields, parsedJsonTag) && len(fields) != 0) {
					continue
				}
				parsedOutput[parsedJsonTag] = parsedVal.Field(j).Interface()
			}
			output[jsonTag] = parsedOutput
			continue
		}

		output[jsonTag] = val.Field(i).Interface()
	}

	return json.Marshal(output)
}

// The data that was parsed from the page.
type HtmlData struct {
	Title              *string            `json:"title"`
	Header             string             `json:"header"`
	Footer             string             `json:"footer"`
	PageHtml           string             `json:"page_html"`
	PageMarkdown       string             `json:"page_markdown"`
	Description        *string            `json:"description"`
	Keywords           *string            `json:"keywords"`
	FullText           string             `json:"full_text"`
	SocialLinks        SocialLinks        `json:"social_links"`
	FacebookProperties FacebookProperties `json:"facebook_properties"`
	TwitterProperties  TwitterProperties  `json:"twitter_properties"`
	Urls               []CrawledUrl       `json:"urls"`
	Emails             []string           `json:"emails"`
	Warnings           []string           `json:"warnings"`
}

type FacebookProperties struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

type TwitterProperties struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

type SocialLinks struct {
	Instagram []string `json:"instagram"`
	LinkedIn  []string `json:"linkedin"`
	Facebook  []string `json:"facebook"`
	YouTube   []string `json:"youtube"`
	Twitter   []string `json:"twitter"`
	Pinterest []string `json:"pinterest"`
	TikTok    []string `json:"tiktok"`
}

func (resp ParseResponse) ToUrlMetadata() (md UrlMetadata) {
	md.OriginalUrl = resp.OriginalUrl
	md.FinalUrl = resp.FinalUrl
	md.Status = resp.Status
	md.ResponseSize = resp.ResponseSize
	md.ResponseTime = resp.ResponseTime
	md.HeadlessUsed = resp.HeadlessUsed
	md.UrlCount = len(resp.Parsed.Urls)
	md.RedirectChain = resp.RedirectChain
	md.TriedUrlOptions = resp.TriedUrlOptions
	md.Instagram = resp.Parsed.SocialLinks.Instagram
	md.LinkedIn = resp.Parsed.SocialLinks.LinkedIn
	md.Facebook = resp.Parsed.SocialLinks.Facebook
	md.YouTube = resp.Parsed.SocialLinks.YouTube
	md.Twitter = resp.Parsed.SocialLinks.Twitter
	md.Pinterest = resp.Parsed.SocialLinks.Pinterest
	md.TikTok = resp.Parsed.SocialLinks.TikTok

	if resp.Parsed.Title != nil {
		md.HtmlTitle = *resp.Parsed.Title
	}
	if resp.Error != nil {
		md.ErrorReason = resp.Error.Reason
		md.ErrorType = resp.Error.Type
		md.ErrorCode = resp.Error.Code
	}

	return md
}

func (resp ParseResponse) ToDomainMetadata() (md DomainMetadata) {
	if link, err := url.Parse(resp.OriginalUrl); err == nil {
		if !link.IsAbs() {
			link, err = url.Parse("http://" + resp.OriginalUrl)
		}
		if err == nil {
			md.Domain = link.Host
		}
	}
	md.Certificate = resp.Certificate
	if resp.RobotsTxt != nil {
		md.RobotsTxt = *resp.RobotsTxt
	}

	return md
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
