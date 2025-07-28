package eventprocessing

import (
	"context"
	"encoding/json"

	"crawler/internal/executor/messaging"
	"crawler/pkg/errors"
	"crawler/pkg/models"
	"crawler/pkg/urls"
	"crawler/pkg/util/channels"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ChannelState struct {
	IncomingRequests chan messaging.IncomingRequestEvent
	ScraperRequests  chan messaging.ScraperRequestEvent
	ScraperResponses chan messaging.ScraperResponseEvent
}

func (ep *EventProcessor) emitScraperRequest(
	ctx context.Context,
	logger *zap.SugaredLogger,
	requestEvent messaging.ScraperRequestEvent,
	domainLock bool,
) error {
	logger.Debug("Emitting request")
	locked, err := ep.state.TryLockDomain(
		ctx,
		requestEvent.Domain,
		requestEvent.RequestID,
	)
	if err != nil {
		return errors.NewStateProviderError(
			"Got an error while trying to lock domain",
			nil,
			err,
		)
	}
	if locked || !domainLock {
		if err := ep.eventProvider.FireScraperRequest(logger, requestEvent); err != nil {
			return errors.NewEventProviderError(
				"Failed to fire crawler request",
				nil,
				err,
			)
		}
	} else {
		if err := ep.state.AddPendingRequests(ctx, []uuid.UUID{requestEvent.RequestID}, requestEvent.Domain); err != nil {
			return errors.NewStateProviderError("Failed to add pending request", nil, err)
		}
	}

	return nil
}

func (ep *EventProcessor) emitIncomingRequests(
	ctx context.Context,
	urls []urls.ScrapedURL,
	r models.MapReduceRequest,
	domain string,
) (<-chan models.ExecutorResponse, error) {
	newRequest := r.ConvertToSingleRequest()

	chs := make([]chan models.ExecutorResponse, len(urls))
	for i := range chs {
		chs[i] = make(chan models.ExecutorResponse)
	}

	for i, url := range urls {
		newRequest.URL = url.FinalURL()
		newUUID := uuid.New()
		// TODO(nrydanov): Do there smth better
		serializedBody, err := json.Marshal(newRequest)
		if err != nil {
			return nil, err
		}
		if err = ep.state.SaveRequestBody(
			ctx,
			newUUID,
			serializedBody,
			domain,
		); err != nil {
			return nil, errors.NewStateProviderError(
				"Error while saving request body",
				nil,
				err,
			)
		}

		if err := ep.eventProvider.FireIncomingRequest(zap.S(),
			messaging.IncomingRequestEvent{
				RequestID:  newUUID,
				Request:    &newRequest,
				CallbackCh: chs[i],
			}); err != nil {
			return nil, errors.NewEventProviderError(
				"Error while firing crawler request",
				nil,
				err,
			)
		}
	}

	return channels.FanIn(ctx, channels.ConvertReadOnly(chs)...), nil
}
