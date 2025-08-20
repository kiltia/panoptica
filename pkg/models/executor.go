package models

import (
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"

	"crawler/pkg/urls"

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

type DebugKey string

type DebugStep map[DebugKey]any

func (d DebugStep) Add(key DebugKey, data ...urls.ScrapedURL) {
	_, ok := d[key]
	if !ok {
		d[key] = make([]urls.ScrapedURL, 0)
	}

	v := d[key].([]urls.ScrapedURL)
	d[key] = append(v, data...)
}

func (d DebugStep) AddLLMData(selectPrompt string) {
	d[KeyLLMData] = selectPrompt
}

const (
	KeyRobots       DebugKey = "disallowed"
	KeyTraversed    DebugKey = "traversed"
	KeyUseless      DebugKey = "useless"
	KeyNotParsed    DebugKey = "not_parsed"
	KeyAvailable    DebugKey = "available_urls"
	KeyPrefiltered  DebugKey = "prefiltered_urls"
	KeySuggested    DebugKey = "suggested_urls"
	KeySelected     DebugKey = "selected_urls"
	KeyHallucinated DebugKey = "hallucinated"
	KeyLLMData      DebugKey = "llm_data"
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

type Result struct {
	Results       []TaskResult `json:"results,omitzero"`
	ReducedResult TaskResult   `json:"reduced,omitzero"`
}

type ExecutorResponse struct {
	Responses []ScrapeResponse `json:"responses"`
	// Should only be set in case of internal executor error
	Error           error       `json:"error"`
	ExecutionResult Result      `json:"result,omitzero"`
	DebugInfo       []DebugStep `json:"debug,omitzero"`
}

type LLMExecutionOptions struct {
	URLSelectionOptions     TaskOptions      `json:"url_selection_options"     validate:"omitempty"                 description:"These options control URL selection behavior"`
	PageProcessingOptions   TaskOptions      `json:"page_processing_options"   validate:"omitempty"                 description:"These options control how single page is processed"`
	ResultProcessingOptions TaskOptions      `json:"result_processing_options" validate:"omitempty"                 description:"These options control how results of page processing are aggregated in a final result"`
	Model                   string           `json:"model"                     validate:"required"                  description:"Model to use for LLM processing"`
	GroupingStrategy        GroupingStrategy `json:"grouping_strategy"         validate:"required,oneof=page chunk" description:"Whether to group text by page or by chunks of certain length"                          enums:"page,chunk" default:"chunk"`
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
	EnableCrawlDelay bool          `                                       query:"enable_crawl_delay" description:"There will be delay between request according to robots.txt"`
	EnableDomainLock bool          `                                       query:"enable_domain_lock" description:"Only 1 request per domain can be sent simultaneously"`
	Polite           bool          `                                       query:"polite"             description:"Shortcut for EnableCrawlDelay=true, EnableDomainLock=true and SkipRobotsCheck=false"`
	Debug            bool          `                                       query:"debug"              description:"Enable debug mode"`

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
	LLMExecutionOptions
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
