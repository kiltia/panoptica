package eventprocessing

import (
	"context"
	"encoding/json"

	"crawler/pkg/errors"
	"crawler/pkg/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (ep *EventProcessor) handlePubsubMessage(
	ctx context.Context,
	logger *zap.SugaredLogger,
	msg []byte,
	requestID uuid.UUID,
) (*models.ScrapeResponse, *errors.CrawlerError) {
	resp := models.ScrapeResponse{}

	if err := json.Unmarshal(msg, &resp); err != nil {
		logger.Errorw("Error while unmarshalling message", "error", err)
		return nil, errors.NewPubsubProviderError(
			"Error while unmarshalling message",
			nil,
			err,
		)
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
		return nil, errors.NewStorageProviderError(
			"Error while getting response",
			nil,
			err,
		)
	}
	logger.Debug("Handler got response from storage provider")

	p, err := parseResponse(body)
	if err != nil {
		logger.Errorw("Error while parsing response", "error", err)
		return nil, errors.NewUnexpectedError(
			"Error while parsing response",
			nil,
			err,
		)
	}
	return p, nil
}
