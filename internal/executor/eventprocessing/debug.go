package eventprocessing

import (
	"crawler/pkg/models"
	"crawler/pkg/urls"
)

// DebugCollector defines the interface for collecting debug information during page traversal
type DebugCollector interface {
	AddFilteredByRobots(depth int, s urls.ScrapedURL)
	AddFilteredAsTraversed(depth int, s urls.ScrapedURL)
	AddFilteredAsUseless(depth int, s urls.ScrapedURL)
	AddFilteredAsNotParsed(depth int, s urls.ScrapedURL)
	AddAvailableURLs(depth int, available map[urls.RawURL]urls.ScrapedURL)
	AddPrefilteredURLs(depth int, s []urls.ScrapedURL)
	AddLLMData(depth int, s []urls.ScrapedURL, prompt string)
	AddSelectedURLs(depth int, s []urls.ScrapedURL)
	AddHallucinated(depth int, url string)
	GetAllSteps() []*models.DebugStep
}

// RealDebugCollector manages all debug steps and actually collects debug information
type RealDebugCollector struct {
	steps []*models.DebugStep
}

func NewRealDebugCollector() *RealDebugCollector {
	return &RealDebugCollector{
		steps: make([]*models.DebugStep, 0),
	}
}

func (r *RealDebugCollector) ensureStepExists(depth int) {
	// Extend steps slice if needed
	for len(r.steps) <= depth {
		r.steps = append(r.steps, &models.DebugStep{})
	}
}

func (r *RealDebugCollector) AddFilteredByRobots(depth int, s urls.ScrapedURL) {
	r.ensureStepExists(depth)
	r.steps[depth].AddFilteredByRobots(s)
}

func (r *RealDebugCollector) AddFilteredAsTraversed(
	depth int,
	s urls.ScrapedURL,
) {
	r.ensureStepExists(depth)
	r.steps[depth].AddFilteredAsTraversed(s)
}

func (r *RealDebugCollector) AddFilteredAsUseless(
	depth int,
	s urls.ScrapedURL,
) {
	r.ensureStepExists(depth)
	r.steps[depth].AddFilteredAsUseless(s)
}

func (r *RealDebugCollector) AddFilteredAsNotParsed(
	depth int,
	s urls.ScrapedURL,
) {
	r.ensureStepExists(depth)
	r.steps[depth].AddFilteredAsNotParsed(s)
}

func (r *RealDebugCollector) AddAvailableURLs(
	depth int,
	available map[urls.RawURL]urls.ScrapedURL,
) {
	r.ensureStepExists(depth)
	r.steps[depth].AddAvailableURLs(available)
}

func (r *RealDebugCollector) AddPrefilteredURLs(
	depth int,
	s []urls.ScrapedURL,
) {
	r.ensureStepExists(depth)
	r.steps[depth].AddPrefilteredURLs(s)
}

func (r *RealDebugCollector) AddLLMData(
	depth int,
	s []urls.ScrapedURL,
	prompt string,
) {
	r.ensureStepExists(depth)
	r.steps[depth].AddLLMData(s, prompt)
}

func (r *RealDebugCollector) AddSelectedURLs(depth int, s []urls.ScrapedURL) {
	r.ensureStepExists(depth)
	r.steps[depth].AddSelectedURLs(s)
}

func (r *RealDebugCollector) AddHallucinated(depth int, url string) {
	r.ensureStepExists(depth)
	r.steps[depth].Hallucinated = append(r.steps[depth].Hallucinated, url)
}

func (r *RealDebugCollector) GetAllSteps() []*models.DebugStep {
	return r.steps
}

// NoOpDebugCollector is a no-op implementation that discards all debug information
type NoOpDebugCollector struct{}

func NewNoOpDebugCollector() *NoOpDebugCollector {
	return &NoOpDebugCollector{}
}

func (n *NoOpDebugCollector) AddFilteredByRobots(
	depth int,
	s urls.ScrapedURL,
) {
}

func (n *NoOpDebugCollector) AddFilteredAsTraversed(
	depth int,
	s urls.ScrapedURL,
) {
}

func (n *NoOpDebugCollector) AddFilteredAsUseless(
	depth int,
	s urls.ScrapedURL,
) {
}

func (n *NoOpDebugCollector) AddFilteredAsNotParsed(
	depth int,
	s urls.ScrapedURL,
) {
}

func (n *NoOpDebugCollector) AddAvailableURLs(
	depth int,
	available map[urls.RawURL]urls.ScrapedURL,
) {
}

func (n *NoOpDebugCollector) AddPrefilteredURLs(
	depth int,
	s []urls.ScrapedURL,
) {
}

func (n *NoOpDebugCollector) AddLLMData(
	depth int,
	s []urls.ScrapedURL,
	prompt string,
) {
}

func (n *NoOpDebugCollector) AddSelectedURLs(depth int, s []urls.ScrapedURL) {}

func (n *NoOpDebugCollector) AddHallucinated(depth int, url string) {}

func (n *NoOpDebugCollector) GetAllSteps() []*models.DebugStep {
	return nil
}

// NewDebugCollector creates the appropriate debug collector based on whether debug is enabled
func NewDebugCollector(writeDebugInfo bool) DebugCollector {
	if writeDebugInfo {
		return NewRealDebugCollector()
	}
	return NewNoOpDebugCollector()
}
