package scraper

import (
	"net/http"

	"crawler/pkg/cache"
	"crawler/pkg/cert"
	"crawler/pkg/urls"
	"crawler/pkg/util"

	"resty.dev/v3"
)

// FetcherResult represents data that has been gathered as a result
// of the fetching process.
type FetcherResult struct {
	Cache          *cache.CacheEntry[cache.CachedWebpage] `json:"cache"`
	Content        *string                                `json:"-"                  validate:"required"`
	StatusCode     int16                                  `json:"status"             validate:"required"`
	Certificate    []byte                                 `json:"-"`
	Redirects      []string                               `json:"redirect_chain"     validate:"required"`
	FinalURL       string                                 `json:"final_url"          validate:"required"`
	ResponseSize   *int64                                 `json:"response_size"      validate:"required"`
	ResponseTime   *float64                               `json:"response_time"      validate:"required"`
	Headers        http.Header                            `json:"-"                  validate:"required"`
	HeadlessUsed   bool                                   `json:"headless_used"`
	RequestHeaders http.Header                            `json:"-"                  validate:"required"`
	Encoding       string                                 `json:"encoding"           validate:"required"`
	UserAgent      string                                 `json:"request_user_agent" validate:"required"`
}

func (fd *FetcherResult) CanBeParsed() bool {
	return fd.StatusCode != 0
}

func FetcherResultFromCached(
	cacheEntry *cache.CacheEntry[cache.CachedWebpage],
) FetcherResult {
	data := cacheEntry.Data
	c := string(data.Content)
	return FetcherResult{
		FinalURL:       data.URL,
		Content:        &c,
		StatusCode:     data.StatusCode,
		Certificate:    data.Certificate,
		Redirects:      data.Redirects,
		ResponseSize:   data.ResponseSize,
		ResponseTime:   data.ResponseTime,
		Headers:        data.Headers,
		HeadlessUsed:   data.HeadlessUsed,
		RequestHeaders: data.RequestHeaders,
		Encoding:       data.Encoding,
		UserAgent:      data.UserAgent,
		Cache:          cacheEntry,
	}
}

func FetcherResultFromResponse(
	resp *resty.Response,
) (FetcherResult, error) {
	var certData []byte
	var err error
	if resp.RawResponse.TLS != nil &&
		len(resp.RawResponse.TLS.PeerCertificates) > 0 {
		certData = resp.RawResponse.TLS.PeerCertificates[0].Raw
	}

	status := int16(resp.StatusCode())
	size := resp.Size()
	time := resp.Duration().Seconds()
	content := resp.String()
	content, encoding, err := util.ToUtf8(resp.Header(), resp.Bytes())

	return FetcherResult{
		Headers:        resp.Header(),
		StatusCode:     status,
		FinalURL:       resp.Request.URL,
		ResponseSize:   &size,
		ResponseTime:   &time,
		Content:        &content,
		Certificate:    certData,
		Encoding:       encoding,
		RequestHeaders: resp.Request.Header,
		UserAgent:      resp.Header().Get("User-Agent"),
	}, err
}

func (fd FetcherResult) ToCached() cache.CachedWebpage {
	c := []byte(*fd.Content)
	return cache.CachedWebpage{
		URL:            fd.FinalURL,
		Content:        c,
		StatusCode:     fd.StatusCode,
		Certificate:    fd.Certificate,
		Redirects:      fd.Redirects,
		ResponseSize:   fd.ResponseSize,
		ResponseTime:   fd.ResponseTime,
		Headers:        fd.Headers,
		HeadlessUsed:   fd.HeadlessUsed,
		RequestHeaders: fd.RequestHeaders,
		UserAgent:      fd.UserAgent,
		Encoding:       fd.Encoding,
	}
}

// ParserResult represents parsing stage result.
type ParserResult struct {
	HTMLData        HTMLData              `json:"parsed"`
	CertificateInfo *cert.CertificateInfo `json:"certificate"`
}

// HTMLData is data that was parsed from the page.
type HTMLData struct {
	Title              *string            `json:"title"`
	Header             string             `json:"header"`
	Footer             string             `json:"footer"`
	PageHTML           string             `json:"page_html"`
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

type FetchOptions struct {
	URL                   string
	Strat                 HeadlessStrategy
	HeadlessRandomPercent int
	ForceRefresh          bool
	SkipRobotsCheck       bool
	URLParser             ContentParserType
}
