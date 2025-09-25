package scraper

import (
	"fmt"
	"reflect"

	"github.com/goccy/go-json"
	"resty.dev/v3"
)

type ScrapingMode int

const (
	Unspecified ScrapingMode = iota
	SimpleMode
	HeadlessMode
	SmartMode
)

// NOTE(nrydanov): this is a workaround for the period we do not use protobuf
// directly.
func (s *ScrapingMode) UnmarshalJSON(data []byte) error {
	// Сначала пробуем как число
	var value int
	if err := json.Unmarshal(data, &value); err == nil {
		*s = ScrapingMode(value)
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
		*s = Unspecified
	case "MODE_SIMPLE":
		*s = SimpleMode
	case "MODE_HEADLESS":
		*s = HeadlessMode
	case "MODE_SMART":
		*s = SmartMode
	default:
		return fmt.Errorf("unknown scraping mode: %s", str)
	}
	return nil
}

type ScrapeRequest struct {
	URL             string       `query:"url"               json:"url"               copier:"must,nopanic"`
	Fields          []string     `query:"field"             json:"fields"            copier:"must,nopanic"`
	Tag             string       `query:"tag"               json:"tag"               copier:"must,nopanic"`
	Mode            ScrapingMode `query:"headless_mode"     json:"headless_mode"     copier:"must,nopanic"`
	SkipRobotsCheck bool         `query:"skip_robots_check" json:"skip_robots_check" copier:"must,nopanic"`
	ForceRefresh    bool         `query:"force_refresh"     json:"force_refresh"     copier:"must,nopanic"`
	ParseMarkdown   bool         `query:"parse_markdown"    json:"parse_markdown"    copier:"must,nopanic"`
	ParseEmails     bool         `query:"parse_emails"      json:"parse_emails"      copier:"must,nopanic"`
	DebugSleep      int          `query:"debug_sleep"       json:"debug_sleep"       copier:"must,nopanic"`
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
