package eventprocessing

import (
	"context"
	"encoding/json"

	"crawler/pkg/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (ep *EventProcessor) handlePubsubMessage(
	ctx context.Context,
	logger *zap.SugaredLogger,
	msg []byte,
	requestID uuid.UUID,
) (*models.ScrapeResponse, error) {
	resp := models.ScrapeResponse{}

	if err := json.Unmarshal(msg, &resp); err != nil {
		logger.Errorw("Error while unmarshalling message", "error", err)
		return nil, err
	}

	if resp.Error != nil {
		logger.Warnw(
			"Request finished with error",
			"error", resp.Error,
		)
		return &resp, nil
	}

	body, err := ep.storage.GetResponse(ctx, requestID)
	if err != nil {
		logger.Errorw("Error while getting response", "error", err)
		return nil, err
	}
	logger.Debug("Handler got response from storage provider")

	return parseResponse(body)
}
