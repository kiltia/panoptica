package urlfilter

import (
	"crawler/pkg/models"
	"crawler/pkg/urls"
)

type DebugKey string

// DebugCollector manages all debug steps and actually collects debug information
type DebugCollector struct {
	steps   []models.DebugStep
	collect bool
}

// NewDebugCollector construct new DebugCollector
func NewDebugCollector(collect bool, depth int) DebugCollector {
	steps := make([]models.DebugStep, depth)
	for i := range steps {
		steps[i] = make(map[models.DebugKey]any)
	}
	return DebugCollector{
		steps:   steps,
		collect: collect,
	}
}

func (r *DebugCollector) GetSteps() []models.DebugStep {
	return r.steps
}

func (r *DebugCollector) Add(
	depth int,
	key models.DebugKey,
	urls ...urls.ScrapedURL,
) {
	if !r.collect {
		return
	}

	r.steps[depth].Add(key, urls...)
}

func (r *DebugCollector) AddLLMData(depth int, selectPrompt string) {
	if !r.collect {
		return
	}

	r.steps[depth].AddLLMData(selectPrompt)
}
