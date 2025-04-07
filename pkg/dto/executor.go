package dto

import (
	"encoding/json"
	"fmt"
)

// TODO(evgenymng): rename to scraper
type CrawlerResponse struct {
	RawBody     map[string]any
	PartialBody PartialParseBody
}

type PartialParsed struct {
	Urls []CrawledUrl `json:"urls"`
}

func (r *PartialParseBody) GetCrawledUrls() []string {
	var urls []string
	for _, url := range r.Parsed.Urls {
		urls = append(urls, url.FinalUrl)
	}
	return urls
}

func (r ParseRequest) ToQueryParams() (map[string]string, error) {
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
