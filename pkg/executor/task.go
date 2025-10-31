package executor

import "github.com/goccy/go-json"

const (
	GroupingStrategyPage  GroupingStrategy = "page"
	GroupingStrategyChunk GroupingStrategy = "chunk"
)

type TaskOptions struct {
	Prompt string          `json:"prompt"`
	Config json.RawMessage `json:"config"`
}

type TaskResult struct {
	SourceURL string          `json:"source_url"`
	Analysis  json.RawMessage `json:"analysis"`
	Error     error           `json:"error"`
}

type ExecutionResult struct {
	Results       []TaskResult `json:"results,omitzero"`
	ReducedResult TaskResult   `json:"reduced,omitzero"`
}
