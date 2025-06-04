package internal

import (
	"encoding/json"

	"crawler/pkg/dto"

	"go.uber.org/zap"
)

func parseResponse(
	raw []byte,
) (*dto.ParseResponse, error) {
	var result dto.ParseResponse
	if err := json.Unmarshal(raw, &result); err != nil {
		zap.S().Errorw("JSON unmarshal error", "error", err)
		return &dto.ParseResponse{}, err
	}

	return &result, nil
}
