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
) (*models.ScrapeResponse, error) {
	resp := models.ScrapeResponse{}
	zap.S().Debugw("Got message from pubsub", "message", string(msg))

	if err := json.Unmarshal(msg, &resp); err != nil {
		return nil, errors.New(
			errors.ErrorTypeUnexpected,
			"unmarshalling message",
			errors.WithInner(err),
		)
	}

	if resp.Error != nil {
		logger.Warnw(
			"Request finished with error",
			"error", resp.Error.Error(),
		)
		return &resp, nil
	}

	body, err := ep.storage.GetResponse(ctx, requestID)
	zap.S().
		Debugw("Got response from storage provider", "request_id", requestID.String(), "body_size", len(body))
	if err != nil {
		return nil, errors.New(
			errors.ErrorTypeComponent,
			"getting response",
			errors.WithErrorCode(errors.ErrorCodeStorageError),
		)
	}
	logger.Debug("Handler got response from storage provider")

	return parseResponse(body)
}
