package eventprocessor

import (
	"context"
	"encoding/json"

	"crawler/internal/executor/messaging"
	"crawler/pkg/dto"
	"crawler/pkg/headers"
	"crawler/pkg/util/channels"

	"github.com/google/uuid"
	"github.com/temoto/robotstxt"
	"go.uber.org/zap"
)

type ChannelState struct {
	IncomingRequests chan *messaging.IncomingRequestEvent
	CrawlerRequests  chan *messaging.ScraperRequestEvent
	ScraperResponses chan *messaging.ScraperResponseEvent
}

func (ep *EventProcessor) emitRequestChecked(
	ctx context.Context,
	logger *zap.SugaredLogger,
	ev *messaging.IncomingRequestEvent,
) (bool, error) {
	logger.Debug("Emitting request")

	var requestEvent messaging.ScraperRequestEvent
	requestEvent.AddExternalData(ev)
	if !ev.Request.SkipRobotsCheck {
		robotsData, err := ep.getRobotsTxt(ev.Domain)
		if err != nil {
			logger.Debugw("Error while getting robots.txt", "error", err)
			robotsData = &robotstxt.RobotsData{}
		}
		if ok, err := ep.checkRobotsTxt(
			logger,
			robotsData,
			ev.Request.Url,
			ev.Request.HeadlessStrategy,
		); !ok {
			logger.Debug("Robots.txt doesn't allow crawling")
			return false, nil
		} else if err != nil {
			logger.Errorw("Error while checking robots.txt", "error", err)
			return false, err
		} else {
			logger.Debugw("Robots.txt allows crawling")
		}

		if ev.Request.EnableCrawlDelay {
			requestEvent.SimpleWait = robotsData.FindGroup(
				headers.SimpleUserAgent,
			).CrawlDelay
			requestEvent.HeadlessWait = robotsData.FindGroup(
				headers.HeadlessUserAgent,
			).CrawlDelay
		}
	}

	if err := ep.submitRequest(
		ctx,
		logger,
		&requestEvent,
		!ev.Request.EnableDomainLock,
	); err != nil {
		logger.Errorw("Error while emitting scraper request", "error", err)
		return false, err
	}

	return true, nil
}

func (ep *EventProcessor) submitRequest(
	ctx context.Context,
	logger *zap.SugaredLogger,
	ev *messaging.ScraperRequestEvent,
	bypassLock bool,
) error {
	locked, err := ep.state.TryLockDomain(
		ctx,
		ev.Domain,
		ev.RequestId,
	)
	if err != nil {
		logger.Errorw(
			"Got an error while trying to lock domain",
			"error", err,
		)
		return err
	} else {
		logger.Debug("Domain is locked")
	}

	if locked || bypassLock {
		if err := ep.eventProvider.FireScraperRequest(logger, ev); err != nil {
			logger.Errorw("Failed to fire crawler request", "error", err)
			return err
		} else {
			logger.Debug("Fired new crawler request")
		}
	} else {
		if err := ep.state.AddPendingRequests(ctx, []uuid.UUID{ev.RequestId}, ev.Domain); err != nil {
			logger.Errorw("Failed to add pending requests", "error", err)
			return err
		} else {
			logger.Debug("Added URL to list of pending URLs for domain")
		}
	}

	return nil
}

func (ep *EventProcessor) emitRequests(
	ctx context.Context,
	logger *zap.SugaredLogger,
	urls []string,
	ev *messaging.IncomingRequestEvent,
) (<-chan *dto.ExecutorResponse, error) {
	request := ev.Request
	request.ExecutionMode = dto.StrategySingle

	chs := make([]chan *dto.ExecutorResponse, len(urls))
	for i := range chs {
		chs[i] = make(chan *dto.ExecutorResponse)
	}

	for i, url := range urls {
		request.Url = url
		// TODO(nrydanov): Do there smth better
		serializedBody, err := json.Marshal(request)
		if err != nil {
			logger.Errorw(
				"Error while marshalling request", "error", err,
			)
			return nil, err
		}
		err = ep.state.SaveRequestBody(
			ctx,
			ev.RequestId,
			serializedBody,
			ev.Domain,
		)
		if err != nil {
			logger.Errorw(
				"Error while saving request body", "error", err,
			)
			return nil, err
		}

		err = ep.eventProvider.FireIncomingRequest(zap.S(),
			&messaging.IncomingRequestEvent{
				RequestId:  uuid.New(),
				Domain:     ev.Domain,
				Request:    request,
				CallbackCh: chs[i],
			})
		if err != nil {
			logger.Errorw(
				"Error while firing crawler request", "error", err,
			)
			return nil, err
		}
	}

	return channels.FanIn(ctx, channels.ConvertReadOnly(chs)...), nil
}
