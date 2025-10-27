// Package debug is executor subpackage and contains debug-related entities.
package debug

import "crawler/pkg/urls"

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
