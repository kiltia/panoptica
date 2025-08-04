package eventprocessing

import (
	"context"

	"github.com/goccy/go-json"

	"crawler/pkg/errors"
	"crawler/pkg/models"

	"github.com/google/uuid"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func (ep *EventProcessor) handlePubsubMessage(
	ctx context.Context,
	msg []byte,
	requestID uuid.UUID,
) (*models.ScrapeResponse, error) {
	resp := models.ScrapeResponse{}
	otelzap.S().
		Ctx(ctx).
		Debugw("Got message from pubsub", "message", string(msg))

	if err := json.Unmarshal(msg, &resp); err != nil {
		return nil, errors.New(
			errors.ErrorTypeUnexpected,
			"unmarshalling message",
			errors.WithInner(err),
		)
	}

	if resp.Error != nil {
		return &resp, resp.Error
	}

	body, err := ep.storage.GetResponse(ctx, requestID)
	otelzap.S().
		Ctx(ctx).
		Debugw("Got response from storage provider", "body_size", len(body))
	if err != nil {
		return nil, errors.New(
			errors.ErrorTypeComponent,
			"getting response",
			errors.WithErrorCode(errors.ErrorCodeStorageError),
		)
	}
	otelzap.Ctx(ctx).Debug("Handler got response from storage provider")

	return parseResponse(body)
}
