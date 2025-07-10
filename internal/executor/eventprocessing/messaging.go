package eventprocessing

import (
	"context"
	"encoding/json"

	"crawler/internal/executor/messaging"
	"crawler/pkg/errors"
	"crawler/pkg/headers"
	"crawler/pkg/models"
	"crawler/pkg/urls"
	"crawler/pkg/util/channels"

	"github.com/google/uuid"
	"github.com/temoto/robotstxt"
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
	ev messaging.IncomingRequestEvent,
	robotsData *robotstxt.RobotsData,
) error {
	logger.Debug("Emitting request")

	var requestEvent messaging.ScraperRequestEvent
	requestEvent.AddExternalData(ev)

	if ev.Request.EnableCrawlDelay {
		requestEvent.SimpleWait = robotsData.FindGroup(
			headers.SimpleUserAgent,
		).CrawlDelay
		requestEvent.HeadlessWait = robotsData.FindGroup(
			headers.HeadlessUserAgent,
		).CrawlDelay
	}

	if err := ep.fireAndForget(
		ctx,
		logger,
		requestEvent,
		!ev.Request.EnableDomainLock,
	); err != nil {
		logger.Errorw("Error while emitting scraper request", "error", err)
		return err
	}

	return nil
}

func (ep *EventProcessor) fireAndForget(
	ctx context.Context,
	logger *zap.SugaredLogger,
	ev messaging.ScraperRequestEvent,
	bypassLock bool,
) error {
	locked, err := ep.state.TryLockDomain(
		ctx,
		ev.Domain,
		ev.RequestID,
	)
	if err != nil {
		logger.Errorw(
			"Got an error while trying to lock domain",
			"error", err,
		)
		return errors.NewStateProviderError(
			"Got an error while trying to lock domain",
			nil,
			err,
		)
	} else {
		logger.Debug("Tried to lock domain")
	}

	if locked || bypassLock {
		if err := ep.eventProvider.FireScraperRequest(logger, ev); err != nil {
			logger.Errorw("Failed to fire crawler request", "error", err)
			return errors.NewEventProviderError(
				"Failed to fire crawler request",
				nil,
				err,
			)
		} else {
			logger.Debug("Fired new crawler request")
		}
	} else {
		if err := ep.state.AddPendingRequests(ctx, []uuid.UUID{ev.RequestID}, ev.Domain); err != nil {
			logger.Errorw("Failed to add pending request", "error", err)
			return errors.NewStateProviderError("Failed to add pending request", nil, err)
		} else {
			logger.Debug("Added URL to list of pending URLs for domain")
		}
	}

	return nil
}

func (ep *EventProcessor) emitIncomingRequests(
	ctx context.Context,
	logger *zap.SugaredLogger,
	urls []urls.ScrapedURL,
	ev messaging.IncomingRequestEvent,
) (<-chan models.ExecutorResponse, error) {
	request := ev.Request
	request.ExecutionMode = models.StrategySingle
	request.SkipRobotsCheck = true

	chs := make([]chan models.ExecutorResponse, len(urls))
	for i := range chs {
		chs[i] = make(chan models.ExecutorResponse)
	}

	for i, url := range urls {
		request.URL = url.FinalURL()
		// TODO(nrydanov): Do there smth better
		serializedBody, err := json.Marshal(request)
		if err != nil {
			logger.Errorw(
				"Error while marshalling request", "error", err,
			)
			return nil, err
		}
		if err = ep.state.SaveRequestBody(
			ctx,
			ev.RequestID,
			serializedBody,
			ev.Domain,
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
				RequestID:  uuid.New(),
				Domain:     ev.Domain,
				Request:    request,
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
