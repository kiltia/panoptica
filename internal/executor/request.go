package internal

import (
	"encoding/json"

	"crawler/pkg/dto"
	"crawler/pkg/log"

	"go.uber.org/zap"
)

func parseResponse(
	raw []byte,
) (dto.CrawlerResponse, error) {
	var rawResult map[string]any
	if err := json.Unmarshal(raw, &rawResult); err != nil {
		log.S.Errorw("JSON unmarshal error", zap.Error(err))
		return dto.CrawlerResponse{}, err
	}
	var partialResult dto.PartialParseBody
	if err := json.Unmarshal(raw, &partialResult); err != nil {
		log.S.Errorw(
			"JSON unmarshal error",
			zap.Error(err),
			zap.ByteString("raw", raw),
		)
	}

	return dto.CrawlerResponse{
		RawBody:     rawResult,
		PartialBody: partialResult,
	}, nil
}
