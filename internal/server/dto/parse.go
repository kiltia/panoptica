package dto

import (
	"encoding/json"
	"net/url"
	"reflect"

	"crawler/internal/errors"
	"crawler/internal/fetcher"
	"crawler/internal/fetcher/cache"
	"crawler/internal/metadata"
	"crawler/internal/parser"
	"crawler/internal/parser/certparser"
	"crawler/internal/parser/contparser/htmlparser"
	"crawler/internal/util"
)

// The query parameters, which are sent to the Crawler when
// performing full parse request.
type FullParseRequest struct {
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

// The Crawler response which is returned after the full parse request.
type FullParseResponse struct {
	OriginalUrl      string                              `json:"original_url"`
	Request          FullParseRequest                    `json:"request"`
	Cache            cache.CacheEntry[cache.WebpageData] `json:"cache"`
	Parser           parser.ContentParserType            `json:"parser"`
	FinalUrl         string                              `json:"final_url"`
	RedirectChain    []string                            `json:"redirect_chain"`
	Status           int16                               `json:"status"`
	ResponseSize     int64                               `json:"response_size"`
	ResponseTime     float64                             `json:"response_time"`
	Headers          map[string]string                   `json:"headers"`
	RequestHeaders   map[string]string                   `json:"request_headers"`
	Encoding         string                              `json:"encoding"`
	Certificate      *certparser.CertificateInfo         `json:"certificate"`
	HeadlessUsed     bool                                `json:"headless_used"`
	RequestUserAgent string                              `json:"request_user_agent"`
	Parsed           htmlparser.HtmlData                 `json:"parsed"`
	Error            *errors.CrawlerError                `json:"error"`
	TriedUrlOptions  []string                            `json:"tried_url_options"`
	RobotsTxt        *string                             `json:"-"`
}

func (resp FullParseResponse) MarshalJSON() ([]byte, error) {
	output := make(map[string]interface{})
	fields := resp.Request.Fields

	val := reflect.ValueOf(resp)
	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		jsonTag := field.Tag.Get("json")
		if jsonTag == "-" {
			continue
		}
		if jsonTag == "parsed" {
			parsedOutput := make(map[string]interface{})
			parsedVal := reflect.ValueOf(resp.Parsed)
			parsedType := parsedVal.Type()
			for j := 0; j < parsedVal.NumField(); j++ {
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

func (resp FullParseResponse) ToUrlMetadata() (md metadata.FullParseUrlMetadata) {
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

func (resp FullParseResponse) ToDomainMetadata() (md metadata.FullParseDomainMetadata) {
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
