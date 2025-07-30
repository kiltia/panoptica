package models

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"slices"

	"crawler/pkg/urls"
	"crawler/pkg/util/functools"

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
	SourceURL   string          `json:"source_url"`
	OriginalURL string          `json:"original_url"`
	Result      json.RawMessage `json:"result"`
	Error       error           `json:"error"`
}

type DebugStep struct {
	AvailableURLs       []string          `json:"available_urls,omitzero"`
	PrefilteredURLs     []string          `json:"prefiltered_urls,omitzero"`
	SuggestedURLs       []string          `json:"suggested_urls,omitzero"`
	Hallucinated        []string          `json:"hallucinated,omitzero"`
	SelectedURLs        []urls.ScrapedURL `json:"selected_urls,omitzero"`
	FilteredByRobots    []urls.ScrapedURL `json:"filtered_by_robots,omitzero"`
	FilteredAsTraversed []urls.ScrapedURL `json:"filtered_as_traversed,omitzero"`
	FilteredAsUseless   []urls.ScrapedURL `json:"filtered_as_useless,omitzero"`
	FilteredAsNotParsed []urls.ScrapedURL `json:"filtered_as_not_parsed,omitzero"`
	SelectURLPrompt     string            `json:"select_url_prompt,omitzero"`
	Write               bool              `json:"-"`
}

func (d *DebugStep) AddFilteredByRobots(s urls.ScrapedURL) {
	if !d.Write {
		return
	}
	d.FilteredByRobots = append(d.FilteredByRobots, s)
}

func (d *DebugStep) AddFilteredAsTraversed(s urls.ScrapedURL) {
	if !d.Write {
		return
	}
	d.FilteredAsTraversed = append(d.FilteredAsTraversed, s)
}

func (d *DebugStep) AddFilteredAsUseless(s urls.ScrapedURL) {
	if !d.Write {
		return
	}
	d.FilteredAsUseless = append(d.FilteredAsUseless, s)
}

func (d *DebugStep) AddFilteredAsNotParsed(s urls.ScrapedURL) {
	if !d.Write {
		return
	}
	d.FilteredAsNotParsed = append(d.FilteredAsNotParsed, s)
}

func (d *DebugStep) AddAvailableURLs(
	available map[urls.RawURL]urls.ScrapedURL,
) {
	if !d.Write {
		return
	}
	urlSlice := functools.Map(
		slices.Collect(maps.Values(available)),
		func(u urls.ScrapedURL) string {
			return u.FinalURL()
		},
	)
	d.AvailableURLs = append(d.AvailableURLs, urlSlice...)
}

func (d *DebugStep) AddPrefilteredURLs(s []urls.ScrapedURL) {
	if !d.Write {
		return
	}
	urlSlice := functools.Map(s, func(u urls.ScrapedURL) string {
		return u.FinalURL()
	})
	d.PrefilteredURLs = append(d.PrefilteredURLs, urlSlice...)
}

func (d *DebugStep) AddLLMData(s []urls.ScrapedURL, prompt string) {
	if !d.Write {
		return
	}
	urlSlice := functools.Map(s, func(u urls.ScrapedURL) string {
		return u.FinalURL()
	})
	d.SuggestedURLs = append(d.SuggestedURLs, urlSlice...)
	d.SelectURLPrompt = prompt
}

func (d *DebugStep) AddSelectedURLs(s []urls.ScrapedURL) {
	if !d.Write {
		return
	}
	d.SelectedURLs = append(d.SelectedURLs, s...)
}

type Result struct {
	Results       []TaskResult `json:"results,omitzero"`
	ReducedResult TaskResult   `json:"reduced,omitzero"`
}

type ExecutorResponse struct {
	Responses []ScrapeResponse `json:"responses"`
	// Should only be set in case of internal executor error
	Error           error        `json:"error"`
	ExecutionResult Result       `json:"result,omitzero"`
	DebugInfo       []*DebugStep `json:"debug,omitzero"`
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
	GetRobotsTxtURL() string
	GetRobotsTxtURLs() []string
	ShouldSkipRobotsCheck() bool

	GetBaseRequest() *ExecutorRequest
}

func (r ExecutorRequest) GetRobotsTxtURL() string {
	return fmt.Sprintf("https://%s/robots.txt", r.ParsedURL.Hostname())
}

func (r ExecutorRequest) GetRobotsTxtURLs() []string {
	hostname := r.ParsedURL.Hostname()
	return []string{
		fmt.Sprintf("https://%s/robots.txt", hostname),
		fmt.Sprintf("http://%s/robots.txt", hostname),
	}
}

func (r ExecutorRequest) ShouldSkipRobotsCheck() bool {
	return r.SkipRobotsCheck
}

type MapReduceRequest interface {
	Request
	ConvertToSingleRequest() ExecutorRequest
}

type ExecutorRequest struct {
	ScrapeRequest
	ExecutionMode    ExecutionMode `enums:"single,wv,llm" default:"single"`
	EnableCrawlDelay bool          `query:"enable_crawl_delay"                                                                                 description:"There will be delay between request according to robots.txt"`
	EnableDomainLock bool          `query:"enable_domain_lock"                                                                                 description:"Only 1 request per domain can be sent simultaneously"`
	Polite           bool          `query:"polite"                                                                                             description:"Shortcut for EnableCrawlDelay=true, EnableDomainLock=true and SkipRobotsCheck=false"`
	Debug            bool          `query:"debug"                                                                                              description:"Enable debug mode"`

	// Computed fields
	ParsedURL *url.URL `json:"-"`
}

func (r *ExecutorRequest) GetBaseRequest() *ExecutorRequest {
	return r
}

var _ Request = (*ExecutorRequest)(nil)

type BaseMapReduceRequest struct {
	ExecutorRequest

	// Selects max number of URs will be scraped from domain
	MaxUsefulUrls int `query:"max_useful_urls"`

	// Controls number of iterations of the scraping process
	Depth      int  `query:"depth"`
	StableURLs bool `query:"stable_urls"`
}

type WebVerificationRequest = BaseMapReduceRequest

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
	LLMOptions LLMExecutionOptions `json:"llm_options"`
}

type PartialParsed struct {
	Urls []urls.ScrapedURL `json:"urls"`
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

		tag := fieldType.Tag.Get("query")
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
