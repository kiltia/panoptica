package scraper

import (
	"fmt"
	"net/http"

	"github.com/goccy/go-json"
)

type HeadlessMode int

const (
	ModeSimple HeadlessMode = iota
	ModeHeadless
	ModeSmart
)

// NOTE(nrydanov): this is a workaround for the period we do not use protobuf
// directly.
func (s *HeadlessMode) UnmarshalJSON(data []byte) error {
	// Сначала пробуем как число
	var value int
	if err := json.Unmarshal(data, &value); err == nil {
		*s = HeadlessMode(value)
		return nil
	}

	// Если не число, пробуем как строку
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return fmt.Errorf("cannot unmarshal %s into ScrapingMode", string(data))
	}

	// Простой mapping для protobuf строк
	switch str {
	case "MODE_UNSPECIFIED":
		*s = ModeSimple
	case "MODE_HEADLESS":
		*s = ModeHeadless
	case "MODE_SMART":
		*s = ModeSmart
	default:
		return fmt.Errorf("unknown scraping mode: %s", str)
	}
	return nil
}

type ScrapeRequest struct {
	URL             string       `query:"url"               json:"url"`
	Fields          []string     `query:"field"             json:"fields"`
	Mode            HeadlessMode `query:"headless_mode"     json:"headless_mode"`
	SkipRobotsCheck bool         `query:"skip_robots_check" json:"skip_robots_check"`
	ForceRefresh    bool         `query:"force_refresh"     json:"force_refresh"`
	ParseMarkdown   bool         `query:"parse_markdown"    json:"parse_markdown"`
	ParseEmails     bool         `query:"parse_emails"      json:"parse_emails"`
	DebugSleep      int          `query:"debug_sleep"       json:"debug_sleep"`

	Header http.Header `json:"header"`
}
