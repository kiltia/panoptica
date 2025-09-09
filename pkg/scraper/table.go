package scraper

import (
	"crawler/pkg/cache"
	"crawler/pkg/errors"
)

type TableRequest struct {
	URL              string           `query:"url"               json:"url"                        validate:"required"`
	ForceRefresh     bool             `query:"force_refresh"     json:"force_refresh,omitzero"                                                description:"Force refresh cached data"`
	HeadlessStrategy HeadlessStrategy `query:"headless_browser"  json:"headless_browser,omitzero"  validate:"omitzero,oneof=false true smart" description:"Headless browser mode"                                                                                    enums:"false,true,smart" default:"false"`
	SkipRobotsCheck  bool             `query:"skip_robots_check" json:"skip_robots_check,omitzero"                                            description:"Force skip robots.txt check"`
	ClassNames       []string         `query:"class"             json:"class,omitempty"                                                       description:"HTML class names to match found &lt;table&gt; elements against. Matches all class names if none supplied"`
	UnwrapLinks      bool             `query:"unwrap_links"      json:"unwrap_links,omitzero"                                                 description:"Unwrap links from &lt;a&gt; and similar elements, or just extract their text"`
}

type TableResponse struct {
	OriginalURL      string                                `json:"original_url"`
	Request          TableRequest                          `json:"request"`
	Cache            cache.CacheEntry[cache.CachedWebpage] `json:"cache"`
	FinalURL         string                                `json:"final_url"`
	RedirectChain    []string                              `json:"redirect_chain"`
	Status           int16                                 `json:"status"`
	ResponseSize     *int64                                `json:"response_size"`
	ResponseTime     *float64                              `json:"response_time"`
	Headers          map[string]string                     `json:"headers"`
	RequestHeaders   map[string]string                     `json:"request_headers"`
	Encoding         string                                `json:"encoding"`
	HeadlessUsed     bool                                  `json:"headless_used"`
	RequestUserAgent string                                `json:"request_user_agent"`
	Parsed           []ParsedTable                         `json:"parsed"`
	Error            *errors.CrawlerError                  `json:"error"`
	TriedURLOptions  []string                              `json:"tried_url_options"`
}

func (resp *TableResponse) AddRequestData(
	request *TableRequest,
) {
	resp.Request = *request
	resp.OriginalURL = request.URL
}

func (resp *TableResponse) AddParsedData(
	data []ParsedTable,
) {
	resp.Parsed = data
}

func (resp *TableResponse) AddFetchedData(
	opts []string,
	data *FetcherResult,
) {
	resp.TriedURLOptions = opts
	resp.FinalURL = data.FinalURL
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

// ParsedTable represents a table that was parsed from the page.
type ParsedTable struct {
	Headers    []string            `json:"headers"`
	Rows       []map[string]string `json:"rows"`
	ClassNames []string            `json:"class_names"`
	TableHTML  string              `json:"table_html"`
}

type TableParseData struct {
	ParsedTables []ParsedTable
}
