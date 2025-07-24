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

	if err := func() error {
		locked, err := ep.state.TryLockDomain(ctx, requestEvent.Domain, requestEvent.RequestID)
		if err != nil {
			logger.Errorw("Got an error while trying to lock domain", "error", err)
			return errors.NewStateProviderError("Got an error while trying to lock domain", nil, err)
		} else {
			logger.Debug("Tried to lock domain")
		}
		if locked || !domainLock {
			if err := ep.eventProvider.FireScraperRequest(logger, requestEvent); err != nil {
				logger.Errorw("Failed to fire crawler request", "error", err)
				return errors.NewEventProviderError("Failed to fire crawler request", nil, err)
			} else {
				logger.Debug("Fired new crawler request")
			}
		} else {
			if err := ep.state.AddPendingRequests(ctx, []uuid.UUID{requestEvent.RequestID}, requestEvent.Domain); err != nil {
				logger.Errorw("Failed to add pending request", "error", err)
				return errors.NewStateProviderError("Failed to add pending request", nil, err)
			} else {
				logger.Debug("Added URL to list of pending URLs for domain")
			}
		}
		return nil
	}(); err != nil {
		logger.Errorw("Error while emitting scraper request", "error", err)
		return err
	}

	return nil
}

func (ep *EventProcessor) emitIncomingRequests(
	ctx context.Context,
	logger *zap.SugaredLogger,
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
			logger.Errorw(
				"Error while marshalling request", "error", err,
			)
			return nil, err
		}
		if err = ep.state.SaveRequestBody(
			ctx,
			newUUID,
			serializedBody,
			domain,
		); err != nil {
			logger.Errorw(
				"Error while saving request body", "error", err,
			)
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
			logger.Errorw(
				"Error while firing crawler request", "error", err,
			)
			return nil, errors.NewEventProviderError(
				"Error while firing crawler request",
				nil,
				err,
			)
		}
	}

	return channels.FanIn(ctx, channels.ConvertReadOnly(chs)...), nil
}
