package scraper

import (
	"fmt"
	"reflect"

	"crawler/pkg/urls"

	"resty.dev/v3"
)

type HeadlessStrategy string

const (
	HeadlessStrategyFalse HeadlessStrategy = "false"
	HeadlessStrategyTrue  HeadlessStrategy = "true"
	HeadlessStrategySmart HeadlessStrategy = "smart"
)

type ContentParserType string

const (
	ContentParserHTML ContentParserType = "html"
)

type ScrapeRequest struct {
	URL              string            `query:"url"               json:"url"                        validate:"required"`
	Fields           []string          `query:"field"             json:"fields,omitempty"                                                       description:"Don't return full response, only listed fields"`
	Parser           ContentParserType `query:"parser"            json:"parser"                     validate:"omitempty,oneof=html"             description:"Parser type"                                                       enums:"html"             default:"html"`
	Tag              string            `query:"-"                 json:"tag"                                                                    description:"For the backwards compatibility with the Contact Extractor"`
	HeadlessStrategy HeadlessStrategy  `query:"headless_browser"  json:"headless_browser"           validate:"omitempty,oneof=false true smart" description:"Headless browser mode"                                             enums:"false,true,smart" default:"false"`
	SkipRobotsCheck  bool              `query:"skip_robots_check" json:"skip_robots_check,omitzero"                                             description:"Force skip robots.txt check"`
	ForceRefresh     bool              `query:"force_refresh"     json:"force_refresh"                                                          description:"Force refresh cached data"`
	DebugSleep       int               `query:"debug_sleep"       json:"debug_sleep"                                                            description:"Sleep for a given amount of seconds before returning the response"`
	ParseMarkdown    bool              `query:"parse_markdown"    json:"parse_markdown"                                                         description:"Parse markdown"`
	ParseEmails      bool              `query:"parse_emails"      json:"parse_emails"                                                           description:"Parse emails"`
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

type ScrapeRequestV2 struct {
	URLs             []urls.RawURL     `query:"urls"              json:"urls"                       validate:"required"`
	Fields           []string          `query:"field"             json:"fields,omitempty"                                                       description:"Don't return full response, only listed fields"`
	Parser           ContentParserType `query:"parser"            json:"parser,omitzero"            validate:"omitempty,oneof=html"             description:"Parser type"                                                       enums:"html"             default:"html"`
	Tag              string            `query:"-"                 json:"tag,omitzero"                                                           description:"For the backwards compatibility with the Contact Extractor"`
	HeadlessStrategy HeadlessStrategy  `query:"headless_browser"  json:"headless_browser,omitzero"  validate:"omitempty,oneof=false true smart" description:"Headless browser mode"                                             enums:"false,true,smart" default:"false"`
	SkipRobotsCheck  bool              `query:"skip_robots_check" json:"skip_robots_check,omitzero"                                             description:"Force skip robots.txt check"`
	ForceRefresh     bool              `query:"force_refresh"     json:"force_refresh,omitzero"                                                 description:"Force refresh cached data"`
	DebugSleep       int               `query:"debug_sleep"       json:"debug_sleep,omitzero"                                                   description:"Sleep for a given amount of seconds before returning the response"`
}
