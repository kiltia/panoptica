package models

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"slices"

	"crawler/pkg/errors"
	"crawler/pkg/urls"
	"crawler/pkg/util/functools"

	"github.com/temoto/robotstxt"
	"resty.dev/v3"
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
	Prompt string          `json:"prompt"`
	Config json.RawMessage `json:"config"`
}

type TaskResult struct {
	SourceURL   string               `json:"source_url"`
	OriginalURL string               `json:"original_url"`
	Result      json.RawMessage      `json:"result"`
	Error       *errors.CrawlerError `json:"error"`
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
	Error           error            `json:"error"`
	ExecutionResult Result           `json:"result"`
}

type LLMExecutionOptions struct {
	URLSelectionOptions     TaskOptions      `json:"url_selection_options"     validate:"omitempty"                  description:"These options control URL selection behavior"`
	PageProcessingOptions   TaskOptions      `json:"page_processing_options"   validate:"omitempty"                  description:"These options control how single page is processed"`
	ResultProcessingOptions TaskOptions      `json:"result_processing_options" validate:"omitempty"                  description:"These options control how results of page processing are aggregated in a final result"`
	Model                   string           `json:"model"                                                           description:"A model to use for LLM processing"`
	GroupingStrategy        GroupingStrategy `json:"grouping_strategy"         validate:"omitempty,oneof=page chunk"                                                                                                     enums:"page,chunk" default:"chunk"`
	ChunkSize               int              `json:"chunk_size"`
}

type Request interface {
	GetRobotsTxt(*resty.Client) (*robotstxt.RobotsData, error)

	GetBaseRequest() *ExecutorRequest
}

func (r ExecutorRequest) GetRobotsTxt(
	httpClient *resty.Client,
) (*robotstxt.RobotsData, error) {
	if r.SkipRobotsCheck {
		return &robotstxt.RobotsData{}, nil
	}
	var resp []byte
	var status int
	type robotsResult struct {
		data   []byte
		status int
		err    error
	}
	var results []robotsResult
	for _, schema := range []string{"https", "http"} {
		robotsURL := fmt.Sprintf(
			"%s://%s/robots.txt",
			schema,
			r.ParsedURL.Hostname(),
		)
		r, err := httpClient.R().
			Get(robotsURL)
		if err != nil {
			continue
		}
		results = append(results, robotsResult{
			data:   r.Bytes(),
			status: r.StatusCode(),
			err:    err,
		})
		break
	}

	for _, result := range results {
		if result.err == nil && result.status < 400 {
			return robotstxt.FromStatusAndBytes(result.status, result.data)
		}
	}

	return robotstxt.FromStatusAndBytes(status, resp)
}

type MapReduceRequest interface {
	Request
	ConvertToSingleRequest() ExecutorRequest
}

type ExecutorRequest struct {
	ScrapeRequest
	ExecutionMode    ExecutionMode `query:"mode"               validate:"omitempty,oneof=single wv llm" enums:"single,wv,llm" default:"single" description:"Execution mode controls how and when new scraper requests are sent"`
	EnableCrawlDelay bool          `query:"enable_crawl_delay"                                                                                 description:"There will be delay between request according to robots.txt"`
	EnableDomainLock bool          `query:"enable_domain_lock"                                                                                 description:"Only 1 request per domain can be sent simultaneously"`
	Polite           bool          `query:"polite"                                                                                             description:"Shortcut for EnableCrawlDelay=true, EnableDomainLock=true and SkipRobotsCheck=false"`

	/* Both LLM and WV modes */
	MaxUsefulUrls int `query:"max_useful_urls" validate:"required_unless=ExecutionMode single,ne=0" description:"Selects max number of URLs will be scraped from domain"`
	Depth         int `query:"depth"`

	// These options control LLM mode behavior
	// NOTE(evgenymng): These options will not be used for binding, but they will
	// appear in the marshalled JSON. This is my workaround. @nrydanov is set
	// to rework the entire model.
	LLMOptions     LLMExecutionOptions `json:"llm_options,omitzero" binding:"-"`
	ExecutorFields []string            `form:"executor_fields"    binding:"omitempty"`

	// Computed fields
	ParsedURL *url.URL
}

func (r *ExecutorRequest) GetBaseRequest() *ExecutorRequest {
	return r
}

var _ Request = (*ExecutorRequest)(nil)

type BaseMapReduceRequest struct {
	ExecutorRequest

	// Selects max number of URs will be scraped from domain
	MaxUsefulUrls int `form:"max_useful_urls" binding:"min=1"`

	// Controls number of iterations of the scraping process
	Depth int `form:"depth" binding:"min=1"`
}

func (r *BaseMapReduceRequest) GetBaseRequest() *ExecutorRequest {
	return &r.ExecutorRequest
}

var _ Request = (*BaseMapReduceRequest)(nil)

func (r *BaseMapReduceRequest) ConvertToSingleRequest() ExecutorRequest {
	request := r.ExecutorRequest
	// NOTE(nrydanov): Only single requests are supposed to be used for now
	request.ExecutionMode = StrategySingle
	// NOTE(nrydanov): If request is proxied via Executor, then robots will
	// be checked by him
	request.SkipRobotsCheck = true
	return request
}

type LLMExecutorRequest struct {
	BaseMapReduceRequest
	/* LLM Mode */
	// These options controls LLM mode behaviour
	LLMOptions LLMExecutionOptions `binding:"omitempty" json:"llm_options"`
}

func (r *LLMExecutorRequest) GetExecutorFields() []string {
	return r.ExecutorFields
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

func (r ScrapeRequest) AsRestyRequest(
	client *resty.Client,
) (resty.Request, error) {
	request := client.R()

	v := reflect.ValueOf(r)
	t := reflect.TypeOf(r)

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)

		tag := fieldType.Tag.Get("form")
		if tag == "" || tag == "-" {
			continue
		}

		if !field.CanInterface() {
			continue
		}

		if field.Kind() == reflect.Slice || field.Kind() == reflect.Array {
			for j := 0; j < field.Len(); j++ {
				value := fmt.Sprintf("%v", field.Index(j).Interface())
				if value != "" {
					request.QueryParams.Add(tag, value)
				}
			}
		} else {
			value := fmt.Sprintf("%v", field.Interface())
			if value != "" {
				request.QueryParams.Add(tag, value)
			}
		}
	}

	return *request, nil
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
