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
		return errors.New(
			errors.ErrorTypeComponent,
			"got an error while trying to lock domain",
			errors.WithInner(err),
			errors.WithErrorCode(errors.ErrorCodeStateProviderError),
		)
	}
	if locked || !domainLock {
		if err := ep.eventProvider.FireScraperRequest(logger, requestEvent); err != nil {
			return errors.New(
				errors.ErrorTypeComponent,
				"failed to fire crawler request",
				errors.WithErrorCode(errors.ErrorCodeEventProviderError),
				errors.WithInner(err),
			)
		}
	} else {
		if err := ep.state.AddPendingRequests(ctx, []uuid.UUID{requestEvent.RequestID}, requestEvent.Domain); err != nil {
			return errors.New(
				errors.ErrorTypeComponent,
				"Failed to add pending request",
				errors.WithErrorCode(errors.ErrorCodeStateProviderError),
				errors.WithInner(err),
			)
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
			return nil, errors.New(
				errors.ErrorTypeComponent,
				"Error while saving request body",
				errors.WithInner(err),
				errors.WithErrorCode(errors.ErrorCodeStateProviderError),
			)
		}

		if err := ep.eventProvider.FireIncomingRequest(zap.S(),
			messaging.IncomingRequestEvent{
				RequestID:  newUUID,
				Request:    &newRequest,
				CallbackCh: chs[i],
			}); err != nil {
			return nil, errors.New(
				errors.ErrorTypeComponent,
				"Error while firing crawler request",
				errors.WithInner(err),
			)
		}
	}

	return channels.FanIn(ctx, channels.ConvertReadOnly(chs)...), nil
}
