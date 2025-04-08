package internal

import (
	"encoding/json"

	"crawler/pkg/log"
	"crawler/pkg/parse"
)

func parseResponse(
	raw []byte,
) (parse.CrawlerResponse, error) {
	var rawResult map[string]any
	if err := json.Unmarshal(raw, &rawResult); err != nil {
		log.S.Error("JSON unmarshal error")
		return parse.CrawlerResponse{}, err
	}
	var partialResult parse.PartialParseBody
	if err := json.Unmarshal(raw, &partialResult); err != nil {
		log.S.Error("JSON unmarshal error", err, string(raw))
	}

	return parse.CrawlerResponse{
		RawBody:     rawResult,
		PartialBody: partialResult,
	}, nil
}
