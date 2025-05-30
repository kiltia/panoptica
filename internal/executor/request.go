package internal

import (
	"encoding/json"

	"crawler/pkg/dto"

	"go.uber.org/zap"
)

func parseResponse(
	raw []byte,
) (dto.CrawlerResponse, error) {
	var rawResult map[string]any
	if err := json.Unmarshal(raw, &rawResult); err != nil {
		zap.S().Errorw("JSON unmarshal error", "error", err)
		return dto.CrawlerResponse{}, err
	}
	var partialResult dto.PartialParseBody
	if err := json.Unmarshal(raw, &partialResult); err != nil {
		zap.S().Errorw(
			"JSON unmarshal error",
			err,
			zap.ByteString("raw", raw),
		)
	}

	return dto.CrawlerResponse{
		RawBody:     rawResult,
		PartialBody: partialResult,
	}, nil
}
