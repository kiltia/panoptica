package models

import (
	"crawler/internal/cache"
	"crawler/pkg/errors"
	"crawler/pkg/urls"

	"github.com/goccy/go-json"
)

type HeadlessStrategy string

const (
	HeadlessStrategyFalse HeadlessStrategy = "false"
	HeadlessStrategyTrue  HeadlessStrategy = "true"
	HeadlessStrategySmart HeadlessStrategy = "smart"
)

type ContentParserType string

const (
	ContentParserHtml ContentParserType = "html"
)

type ScrapeRequestV2 struct {
	URLs             []urls.RawURL     `query:"urls"              json:"urls"                       validate:"required"`
	Fields           []string          `query:"field"             json:"fields,omitempty"                                                       description:"Don't return full response, only listed fields"`
	Parser           ContentParserType `query:"parser"            json:"parser,omitzero"            validate:"omitempty,oneof=html"             description:"Parser type"                                                       enums:"html"             default:"html"`
	Tag              string            `query:"-"                 json:"tag,omitzero"                                                           description:"For the backwards compatibility with the Contact Extractor"`
	HeadlessStrategy HeadlessStrategy  `query:"headless_browser"  json:"headless_browser,omitzero"  validate:"omitempty,oneof=false true smart" description:"Headless browser mode"                                             enums:"false,true,smart" default:"false"`
	SkipRobotsCheck  bool              `query:"skip_robots_check" json:"skip_robots_check,omitzero"                                             description:"Force skip robots.txt check"`
	ForceRefresh     bool              `query:"force_refresh"     json:"force_refresh,omitzero"                                                 description:"Force refresh cached data"`
	DebugSleep       int               `query:"debug_sleep"       json:"debug_sleep,omitzero"                                                   description:"Sleep for a given amount of seconds before returning the response"`
}

type ScrapeRequest struct {
	URL              string            `query:"url"               json:"url"                        validate:"required"`
	Fields           []string          `query:"field"             json:"fields,omitempty"                                                       description:"Don't return full response, only listed fields"`
	Parser           ContentParserType `query:"parser"            json:"parser,omitzero"            validate:"omitempty,oneof=html"             description:"Parser type"                                                       enums:"html"             default:"html"`
	Tag              string            `query:"-"                 json:"tag,omitzero"                                                           description:"For the backwards compatibility with the Contact Extractor"`
	HeadlessStrategy HeadlessStrategy  `query:"headless_browser"  json:"headless_browser,omitzero"  validate:"omitempty,oneof=false true smart" description:"Headless browser mode"                                             enums:"false,true,smart" default:"false"`
	SkipRobotsCheck  bool              `query:"skip_robots_check" json:"skip_robots_check,omitzero"                                             description:"Force skip robots.txt check"`
	ForceRefresh     bool              `query:"force_refresh"     json:"force_refresh,omitzero"                                                 description:"Force refresh cached data"`
	DebugSleep       int               `query:"debug_sleep"       json:"debug_sleep,omitzero"                                                   description:"Sleep for a given amount of seconds before returning the response"`
	ParseMarkdown    bool              `query:"parse_markdown"    json:"parse_markdown,omitzero"                                                description:"Parse markdown"`
	ParseEmails      bool              `query:"parse_emails"      json:"parse_emails,omitzero"                                                  description:"Parse emails"`
}

// The Scraper response which is returned after the full parse request.
type ScrapeResponse struct {
	OriginalUrl      string                                `json:"original_url"`
	Request          ScrapeRequest                         `json:"request"`
	Cache            cache.CacheEntry[cache.CachedWebpage] `json:"cache"`
	Parser           ContentParserType                     `json:"parser"`
	FinalUrl         string                                `json:"final_url"`
	RedirectChain    []string                              `json:"redirect_chain"`
	Status           *int16                                `json:"status"`
	ResponseSize     *int64                                `json:"response_size"`
	ResponseTime     *float64                              `json:"response_time"`
	Headers          map[string]string                     `json:"headers"`
	RequestHeaders   map[string]string                     `json:"request_headers"`
	Encoding         string                                `json:"encoding"`
	Certificate      *CertificateInfo                      `json:"certificate"`
	HeadlessUsed     bool                                  `json:"headless_used"`
	RequestUserAgent string                                `json:"request_user_agent"`
	Parsed           HtmlData                              `json:"parsed"`
	Error            *errors.CrawlerError                  `json:"error"`
	TriedUrlOptions  []string                              `json:"tried_url_options"`
	MainPage         bool                                  `json:"-"`
}

// ParseResponse parses the raw response from the scraper.
func ParseResponse(
	raw []byte,
) (*ScrapeResponse, error) {
	var result ScrapeResponse
	if err := json.Unmarshal(raw, &result); err != nil {
		return &ScrapeResponse{}, err
	}

	return &result, nil
}

func (resp *ScrapeResponse) AddRequestData(
	request *ScrapeRequest,
) {
	resp.Request = *request
	resp.OriginalUrl = request.URL
	resp.Parser = request.Parser
}

func (resp *ScrapeResponse) AddParsedData(
	data *ParserResult,
) {
	resp.Certificate = data.CertificateInfo
	resp.Parsed = data.HtmlData
}

func (resp *ScrapeResponse) AddFetchedData(
	opts []string,
	data *FetcherResult,
) {
	resp.TriedUrlOptions = opts
	resp.FinalUrl = data.URL
	resp.RedirectChain = data.Redirects
	resp.Status = data.StatusCode
	resp.HeadlessUsed = data.HeadlessUsed
	resp.RequestUserAgent = data.UserAgent
	resp.ResponseSize = data.ResponseSize
	resp.ResponseTime = data.ResponseTime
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
	Urls               []urls.ScrapedURL  `json:"urls"`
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

func (resp ScrapeResponse) ToUrlMetadata() (md UrlMetadata) {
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

func (resp ScrapeResponse) ToDomainMetadata() (md DomainMetadata) {
	if link, err := urls.ParseRawURL(resp.OriginalUrl); err == nil {
		md.Domain = urls.ExtractDomain(*link)
	}
	md.Certificate = resp.Certificate

	return md
}
