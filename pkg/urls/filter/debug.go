package urlfilter

import (
	"crawler/pkg/executor/debug"
	"crawler/pkg/urls"
)

type DebugKey string

// DebugCollector manages all debug steps and actually collects debug information
type DebugCollector struct {
	steps   []debug.DebugStep
	collect bool
}

// NewDebugCollector construct new DebugCollector
func NewDebugCollector(collect bool, maxDepth int) *DebugCollector {
	steps := make([]debug.DebugStep, maxDepth)
	for i := range steps {
		steps[i] = make(map[debug.DebugKey]any)
	}
	return &DebugCollector{
		steps:   steps,
		collect: collect,
	}
}

func (r *DebugCollector) GetSteps() []debug.DebugStep {
	return r.steps
}

func (r *DebugCollector) Add(
	depth int,
	key debug.DebugKey,
	urls ...urls.ScrapedURL,
) {
	if r == nil {
		return
	}
	if !r.collect {
		return
	}

	r.steps[depth].Add(key, urls...)
}

func (r *DebugCollector) AddLLMData(depth int, selectPrompt string) {
	if r == nil {
		return
	}
	if !r.collect {
		return
	}

	r.steps[depth].AddLLMData(selectPrompt)
}
