package internal

import (
	"encoding/json"

	"crawler/pkg/dto"
	"crawler/pkg/log"
)

func parseResponse(
	raw []byte,
) (dto.CrawlerResponse, error) {
	var rawResult map[string]any
	if err := json.Unmarshal(raw, &rawResult); err != nil {
		log.S.Error("JSON unmarshal error")
		return dto.CrawlerResponse{}, err
	}
	var partialResult dto.PartialParseBody
	if err := json.Unmarshal(raw, &partialResult); err != nil {
		log.S.Error("JSON unmarshal error", err, string(raw))
	}

	return dto.CrawlerResponse{
		RawBody:     rawResult,
		PartialBody: partialResult,
	}, nil
}
