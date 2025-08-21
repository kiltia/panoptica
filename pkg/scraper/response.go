package scraper

import (
	"crawler/pkg/cache"
	"crawler/pkg/errors"
	"crawler/pkg/urls"

	"github.com/goccy/go-json"
)

// ScrapeResponse is model which is returned after the full parse request.
type ScrapeResponse struct {
	FetcherResult
	ParserResult

	Request         ScrapeRequest                         `json:"request"`
	Cache           cache.CacheEntry[cache.CachedWebpage] `json:"cache"`
	OriginalURL     string                                `json:"original_url"`
	Error           *errors.CrawlerError                  `json:"error"`
	Parser          ContentParserType                     `json:"parser"`
	TriedURLOptions []string                              `json:"tried_url_options"`
	MainPage        bool                                  `json:"-"`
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
	resp.OriginalURL = request.URL
	resp.Parser = request.Parser
}

func (resp *ScrapeResponse) AddParsedData(
	data *ParserResult,
) {
	resp.ParserResult = *data
}

func (resp *ScrapeResponse) AddFetchedData(
	opts []string,
	data *FetcherResult,
) {
	resp.TriedURLOptions = opts
	resp.FetcherResult = *data
	if data.Cache != nil {
		resp.Cache = *data.Cache
		resp.Cache.IsFromCache = true
	}
}

func (resp ScrapeResponse) ToURLMetadata() (md URLMetadata) {
	md.OriginalURL = resp.OriginalURL
	md.FinalURL = resp.FinalURL
	md.Status = resp.StatusCode
	md.ResponseSize = resp.ResponseSize
	md.ResponseTime = resp.ResponseTime
	md.HeadlessUsed = resp.HeadlessUsed
	md.URLCount = len(resp.HTMLData.Urls)
	md.RedirectChain = resp.Redirects
	md.TriedURLOptions = resp.TriedURLOptions
	md.Instagram = resp.HTMLData.SocialLinks.Instagram
	md.LinkedIn = resp.HTMLData.SocialLinks.LinkedIn
	md.Facebook = resp.HTMLData.SocialLinks.Facebook
	md.YouTube = resp.HTMLData.SocialLinks.YouTube
	md.Twitter = resp.HTMLData.SocialLinks.Twitter
	md.Pinterest = resp.HTMLData.SocialLinks.Pinterest
	md.TikTok = resp.HTMLData.SocialLinks.TikTok

	if resp.HTMLData.Title != nil {
		md.HTMLTitle = *resp.HTMLData.Title
	}
	if resp.Error != nil {
		md.ErrorReason = resp.Error.Reason
		md.ErrorType = resp.Error.Type
		md.ErrorCode = resp.Error.Code
	}

	return md
}

func (resp ScrapeResponse) ToDomainMetadata() (md DomainMetadata) {
	if link, err := urls.ParseRawURL(resp.OriginalURL); err == nil {
		md.Domain = urls.ExtractDomain(*link)
	}
	md.Certificate = resp.CertificateInfo

	return md
}
