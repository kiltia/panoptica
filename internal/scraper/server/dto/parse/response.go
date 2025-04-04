package parse

import (
	"encoding/json"
	"net/url"
	"reflect"

	"crawler/internal/scraper/errors"
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/fetcher/cache"
	"crawler/internal/scraper/metadata"
	"crawler/internal/scraper/parser"
	"crawler/internal/scraper/parser/certparser"
	"crawler/internal/scraper/parser/contparser/htmlparser"
	"crawler/internal/scraper/util"
)

// The Crawler response which is returned after the full parse request.
type ParseResponse struct {
	OriginalUrl      string                              `json:"original_url"`
	Request          ParseRequest                        `json:"request"`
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

func (resp *ParseResponse) AddRequestData(
	request *ParseRequest,
) {
	resp.Request = *request
	resp.OriginalUrl = request.Url
	resp.Parser = request.Parser
}

func (resp *ParseResponse) AddParsedData(
	data *parser.ParseData,
) {
	resp.Certificate = data.CertificateInfo
	resp.Parsed = data.HtmlData
}

func (resp *ParseResponse) AddFetchedData(
	opts []string,
	data *fetcher.FetchData,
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

func (resp ParseResponse) ToUrlMetadata() (md metadata.FullParseUrlMetadata) {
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

func (resp ParseResponse) ToDomainMetadata() (md metadata.FullParseDomainMetadata) {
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
