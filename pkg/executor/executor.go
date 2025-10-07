// Package executor contains parts of Executor public API.
package executor

import (
	"fmt"
	"net/url"

	"github.com/goccy/go-json"

	"crawler/pkg/executor/debug"
	"crawler/pkg/scraper"
)

type LLMResponse = json.RawMessage

type (
	ExecutionMode    string
	GroupingStrategy string
)

// enum strategy
const (
	ExecutionModeSingle ExecutionMode = "single"
	ExecutionModeWV     ExecutionMode = "wv"
	ExecutionModeLLM    ExecutionMode = "llm"
)

type ExecutorResponse struct {
	Responses []scraper.ScrapeResponse `json:"responses"`
	// Should only be set in case of internal executor error as error handling
	// relies on this invariant.
	Error           error             `json:"error"`
	ExecutionResult ExecutionResult   `json:"result,omitzero"`
	DebugInfo       []debug.DebugStep `json:"debug,omitzero"`
}

// Request is an interface that represents some Executor request (mode).
type Request interface {
	GetRobotsTxtURL() string
	GetRobotsTxtURLs() []string
	ShouldSkipRobotsCheck() bool

	GetBaseRequest() *ExecutorRequest
}

var (
	_ Request = (*ExecutorRequest)(nil)
	_ Request = (*BaseMapReduceRequest)(nil)
	_ Request = (*LLMExecutorRequest)(nil)
)

type MapReduceRequest interface {
	Request
	ConvertToSingleRequest() ExecutorRequest
}

var (
	_ MapReduceRequest = (*BaseMapReduceRequest)(nil)
	_ MapReduceRequest = (*LLMExecutorRequest)(nil)
)

type ExecutorRequest struct {
	scraper.ScrapeRequest
	ExecutionMode    ExecutionMode `copier:"-"`
	EnableCrawlDelay bool          `copier:"must,nopanic"`
	EnableDomainLock bool          `copier:"must,nopanic"`
	Polite           bool          `copier:"must,nopanic"`
	Debug            bool          `copier:"must,nopanic"`

	// Computed fields
	ParsedURL *url.URL `json:"-" copier:"-"`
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

func (r *ExecutorRequest) GetBaseRequest() *ExecutorRequest {
	return r
}
