package dto

import (
	"encoding/json"
	"fmt"

	"crawler/pkg/enum"

	"github.com/gin-gonic/gin"
)

type ExecutionMode string

// enum strategy
const (
	StrategySingle ExecutionMode = "single"
	StrategyWV     ExecutionMode = "wv"
	StrategyLLM    ExecutionMode = "llm"
)

type TaskOptions struct {
	Prompt string `binding:"omitempty" json:"prompt"`
}

type ExecutorResponse struct {
	Responses  []*ScrapeResponse `json:"responses"`
	Error      error             `json:"error,omitempty"`
	TaskResult map[string]any    `json:"task_result,omitempty"`
}

type LLMExecutionOptions struct {
	UrlSelectionOptions     TaskOptions `binding:"omitempty" json:"url_selection_options"`
	PageProcessingOptions   TaskOptions `binding:"omitempty" json:"page_processing_options"`
	ResultProcessingOptions TaskOptions `binding:"omitempty" json:"result_processing_options"`
	Model                   string      `binding:"omitempty" json:"model"`
	MaxUsefulUrls           int         `binding:"omitempty" json:"max_useful_urls"`
}

type Aboba struct {
	Gg string `json:"gg,omitempty"`
}

type ExecutorRequest struct {
	ScrapeRequest
	// Execution mode controls how and when new scraper requests are sent.
	ExecutionMode    ExecutionMode `form:"mode"               binding:"omitempty,oneof=single wv llm" enums:"single,wv,llm"`
	EnableCrawlDelay bool          `form:"enable_crawl_delay" binding:"omitempty"                     enums:"true,false"`
	EnableDomainLock bool          `form:"enable_domain_lock" binding:"omitempty"                     enums:"true,false"`
	// If polite is true, only one request will be sent to the scraper per domain
	Polite     bool                `form:"polite"             binding:"omitempty"                     enums:"true,false"`
	LLMOptions LLMExecutionOptions `                          binding:"omitempty"                                           json:"llm_options"`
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
		r.Parser = enum.ContentParserHtml
	}
	return nil
}

type PartialParsed struct {
	Urls []ScrapedUrl `json:"urls"`
}

func (r *PartialParseBody) GetScrapedUrls() []string {
	var urls []string
	for _, url := range r.Parsed.Urls {
		urls = append(urls, url.FinalUrl)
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
