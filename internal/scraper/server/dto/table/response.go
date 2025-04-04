package table

import (
	"crawler/internal/scraper/errors"
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/fetcher/cache"
	"crawler/internal/scraper/parser/contparser/tableparser"
)

type TableResponse struct {
	OriginalUrl      string                              `json:"original_url"`
	Request          TableRequest                        `json:"request"`
	Cache            cache.CacheEntry[cache.WebpageData] `json:"cache"`
	FinalUrl         string                              `json:"final_url"`
	RedirectChain    []string                            `json:"redirect_chain"`
	Status           int16                               `json:"status"`
	ResponseSize     int64                               `json:"response_size"`
	ResponseTime     float64                             `json:"response_time"`
	Headers          map[string]string                   `json:"headers"`
	RequestHeaders   map[string]string                   `json:"request_headers"`
	Encoding         string                              `json:"encoding"`
	HeadlessUsed     bool                                `json:"headless_used"`
	RequestUserAgent string                              `json:"request_user_agent"`
	Parsed           []tableparser.ParsedTable           `json:"parsed"`
	Error            *errors.CrawlerError                `json:"error"`
	TriedUrlOptions  []string                            `json:"tried_url_options"`
}

func (resp *TableResponse) AddRequestData(
	request *TableRequest,
) {
	resp.Request = *request
	resp.OriginalUrl = request.Url
}

func (resp *TableResponse) AddParsedData(
	data []tableparser.ParsedTable,
) {
	resp.Parsed = data
}

func (resp *TableResponse) AddFetchedData(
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
