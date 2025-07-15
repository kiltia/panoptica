package models

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"crawler/pkg/errors"
	"crawler/pkg/urls"
	"crawler/pkg/util/functools"

	"github.com/gin-gonic/gin"
)

type (
	ExecutionMode    string
	GroupingStrategy string
)

// enum strategy
const (
	StrategySingle ExecutionMode = "single"
	StrategyWV     ExecutionMode = "wv"
	StrategyLLM    ExecutionMode = "llm"
)

const (
	GroupingStrategyPage  GroupingStrategy = "page"
	GroupingStrategyChunk GroupingStrategy = "chunk"
)

type TaskOptions struct {
	Prompt string          `binding:"omitempty" json:"prompt"`
	Config json.RawMessage `binding:"omitempty" json:"config"`
}

type TaskResult struct {
	SourceURL   string               `json:"source_url,omitempty"`
	OriginalURL string               `json:"original_url,omitempty"`
	Result      json.RawMessage      `json:"result"`
	Error       *errors.ScraperError `json:"error"`
}

type DebugStep struct {
	AvailableURLs       []string `json:"available_urls"`
	PrefilteredURLs     []string `json:"prefiltered_urls"`
	SuggestedURLs       []string `json:"suggested_urls"`
	Hallucinated        []string `json:"hallucinated"`
	SelectedURLs        []string `json:"selected_urls"`
	FilteredByRobots    []string `json:"filtered_by_robots"`
	FilteredAsTraversed []string `json:"filtered_as_traversed"`
	FilteredAsUseless   []string `json:"filtered_as_useless"`
	FilteredAsNotParsed []string `json:"filtered_as_not_parsed"`
	SelectURLPrompt     string   `json:"select_url_prompt"`
}

func (d *DebugStep) AddAvailableURLs(
	available map[urls.ShortURLInfo]urls.ScrapedURL,
) {
	urlSlice := functools.Map(
		slices.Collect(maps.Values(available)),
		func(u urls.ScrapedURL) string {
			return u.FinalURL()
		},
	)
	d.AvailableURLs = append(d.AvailableURLs, urlSlice...)
}

func (d *DebugStep) AddPrefilteredURLs(s []urls.ScrapedURL) {
	urlSlice := functools.Map(s, func(u urls.ScrapedURL) string {
		return u.FinalURL()
	})
	d.PrefilteredURLs = append(d.PrefilteredURLs, urlSlice...)
}

func (d *DebugStep) AddLLMData(s []urls.ScrapedURL, prompt string) {
	urlSlice := functools.Map(s, func(u urls.ScrapedURL) string {
		return u.FinalURL()
	})
	d.SuggestedURLs = append(d.SuggestedURLs, urlSlice...)
	d.SelectURLPrompt = prompt
}

func (d *DebugStep) AddSelectedURLs(s []urls.ScrapedURL) {
	urlSlice := functools.Map(s, func(u urls.ScrapedURL) string {
		return u.FinalURL()
	})
	d.SelectedURLs = append(d.SelectedURLs, urlSlice...)
}

type Result struct {
	Results       []TaskResult `json:"results"`
	ReducedResult TaskResult   `json:"reduced"`
	DebugInfo     []*DebugStep `json:"debug"`
}

type ExecutorResponse struct {
	Responses       []ScrapeResponse `json:"responses"`
	Error           error            `json:"error,omitempty"`
	ExecutionResult Result           `json:"result"`
}

type LLMExecutionOptions struct {
	// These options control URL selection behaviour
	URLSelectionOptions TaskOptions `binding:"omitempty" json:"url_selection_options"`
	// These options control how single page is processed
	PageProcessingOptions TaskOptions `binding:"omitempty" json:"page_processing_options"`
	// These options control how results of page processing are aggregated in a final result
	ResultProcessingOptions TaskOptions `binding:"omitempty" json:"result_processing_options"`
	// A model to use for LLM processing
	Model            string           `binding:"omitempty" json:"model"`
	GroupingStrategy GroupingStrategy `binding:"omitempty" json:"grouping_strategy"`
	ChunkSize        int              `binding:"omitempty" json:"chunk_size"`
}

type ExecutorRequest struct {
	ScrapeRequest
	// Execution mode controls how and when new scraper requests are sent.
	ExecutionMode ExecutionMode `form:"mode"               binding:"omitempty,oneof=single wv llm" enums:"single,wv,llm" extensions:"x-order=4"`
	// There will be delay between request according to robots.txt
	EnableCrawlDelay bool `form:"enable_crawl_delay" binding:"omitempty"                     enums:"true,false"    extensions:"x-order=6"`
	// Only 1 request per domain can be sent simultaneously.
	EnableDomainLock bool `form:"enable_domain_lock" binding:"omitempty"                     enums:"true,false"    extensions:"x-order=7"`
	// Shortcut for EnableCrawlDelay=true, EnableDomainLock=true and SkipRobotsCheck=false
	Polite bool `form:"polite"             binding:"omitempty"                     enums:"true,false"    extensions:"x-order=5"`

	/* Both LLM and WV modes */
	// Selects max number of URLs will be scraped from domain
	MaxUsefulUrls int `form:"max_useful_urls" binding:"omitempty"`

	Depth int `form:"depth" binding:"omitempty"`

	/* LLM Mode */
	// These options controls LLM mode behaviour
	LLMOptions LLMExecutionOptions `binding:"omitempty" json:"llm_options"`
}

func (r *ExecutorRequest) FromContext(
	c *gin.Context,
) (err error) {
	if err = c.ShouldBindQuery(r); err != nil {
		return err
	}
	if err = c.ShouldBind(&r.LLMOptions); err != nil {
		return err
	}
	if r.Parser == "" {
		r.Parser = ContentParserHtml
	}
	if r.MaxUsefulUrls == 0 && r.ExecutionMode != StrategySingle {
		return errors.NewBadRequestError(
			"invalid_argument",
			"max_useful_urls must be greater than 0",
			nil,
		)
	}
	// TODO(nrydanov): Add per-mode validation here (see https://github.com/kiltia/crawler/issues/174)
	return err
}

type PartialParsed struct {
	Urls []urls.ScrapedURL `json:"urls"`
}

func (r *PartialParseBody) GetScrapedUrls() []string {
	var urls []string
	for _, url := range r.Parsed.Urls {
		urls = append(urls, url.URL)
	}
	return urls
}

func (r ScrapeRequest) ToQueryParams() (map[string]string, error) {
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
