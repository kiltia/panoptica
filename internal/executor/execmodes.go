package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/url"
	"slices"

	"crawler/internal/executor/config"
	s "crawler/internal/executor/state"
	"crawler/pkg/dto"
	"crawler/pkg/enum"
	"crawler/pkg/errors"
	"crawler/pkg/headers"
	"crawler/pkg/urls"
	"crawler/pkg/util/channels"

	"github.com/google/uuid"
	"github.com/temoto/robotstxt"
	"go.uber.org/zap"
)

func (ep *EventProcessor) singleHandler(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *IncomingRequestEvent,
) error {
	key := fmt.Sprintf(
		"%s:%s:%s",
		s.CrawlingPrefix,
		ev.RequestId,
		s.RedisResponsePostfix,
	)

	middlewareCh := make(chan *dto.ScrapeResponse)

	err := ep.pubsub.Subscribe(logger, ctx, key, func(msg []byte) {
		defer close(middlewareCh)
		resp, err := ep.handlePubsubMessage(ctx, logger, msg, ev.RequestId)
		if err != nil {
			logger.Errorw("Error while handling pubsub message", "error", err)
			return
		}

		middlewareCh <- resp
	})
	if err != nil {
		logger.Errorw("Error while subscribing to response", "error", err)
		return err
	}

	if ok, err := ep.emitRequestChecked(ctx, logger, ev); err != nil {
		logger.Debugw("Error while submitting request", "error", err)
		return err
	} else if !ok {
		zap.S().Debug("Sending disallowed error")
		ev.RespCh <- &dto.ScrapeResponse{
			Error: errors.NewDisallowedError(nil),
		}
		return nil
	}

	select {
	case <-ctx.Done():
		logger.Error("Response subscription is expired, returning an error")
		ev.RespCh <- &dto.ScrapeResponse{
			Error: errors.NewHeadlessTimeoutError("aboba", nil),
		}
	case resp := <-middlewareCh:
		logger.Debug("Handler got response from subscription")
		ev.RespCh <- resp
	}

	return nil
}

func (ep *EventProcessor) webVerificationHandler(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *IncomingRequestEvent,
) error {
	key := fmt.Sprintf(
		"%s:%s:%s",
		s.CrawlingPrefix,
		ev.RequestId,
		s.RedisResponsePostfix,
	)

	middlewareCh := make(chan *dto.ScrapeResponse)

	err := ep.pubsub.Subscribe(logger, ctx, key, func(msg []byte) {
		// TODO(nrydanov): Handle error
		defer close(middlewareCh)

		resp, err := ep.handlePubsubMessage(ctx, logger, msg, ev.RequestId)
		if err != nil {
			logger.Errorw("Error while handling pubsub message", "error", err)
			return
		}

		middlewareCh <- resp

		parsedUrl, err := url.Parse(resp.FinalUrl)
		if err != nil {
			logger.Errorw("Error while parsing url", "error", err)
			return
		}

		filteredUrls := urls.ExtractUsefulUrls(
			parsedUrl,
			resp.Parsed.Urls,
		)

		if !config.C.Crawler.StableUsefulUrls {
			rand.Shuffle(len(filteredUrls), func(i, j int) {
				filteredUrls[i], filteredUrls[j] = filteredUrls[j], filteredUrls[i]
			})
		} else {
			slices.SortFunc(filteredUrls, func(a, b string) int {
				return len(a) - len(b)
			})
		}

		filteredUrls = filteredUrls[:min(config.C.Crawler.MaxUsefulUrls, len(filteredUrls))]

		zap.S().Debugw("Filtered urls", "count", len(filteredUrls))

		fanIn, err := ep.emitRequests(ctx, logger, filteredUrls, ev)
		if err != nil {
			logger.Errorw("Error while emitting requests", "error", err)
			return
		}

		for {
			select {
			case <-ctx.Done():
				return
			case resp, opened := <-fanIn:
				if !opened {
					return
				}
				middlewareCh <- resp
			}
		}
	})
	if err != nil {
		logger.Errorw("Error while subscribing to response", "error", err)
		return err
	}

	if ok, err := ep.emitRequestChecked(ctx, logger, ev); err != nil {
		logger.Errorw("Error while emitting scraper request", "error", err)
		return err
	} else if !ok {
		ev.RespCh <- &dto.ScrapeResponse{
			Error: errors.NewDisallowedError(nil),
		}
		return nil
	}

	for cr := range middlewareCh {
		ev.RespCh <- cr
	}
	return nil
}

func (ep *EventProcessor) emitRequestChecked(
	ctx context.Context,
	logger *zap.SugaredLogger,
	ev *IncomingRequestEvent,
) (bool, error) {
	logger.Debug("Submitting request")

	var requestEvent ScraperRequestEvent
	requestEvent.AddExternalData(ev)
	if !ev.Request.SkipRobotsCheck {
		robotsData, err := ep.getRobotsTxt(ev.Domain)
		if err != nil {
			logger.Debugw("Error while getting robots.txt", "error", err)
			robotsData = &robotstxt.RobotsData{}
		}
		if ok, err := ep.checkRobotsTxt(logger, robotsData, ev.Request.Url, ev.Request.HeadlessStrategy); !ok {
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

	if err := ep.emitRequestEvent(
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

func (ep *EventProcessor) emitRequestEvent(
	ctx context.Context,
	logger *zap.SugaredLogger,
	ev *ScraperRequestEvent,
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
	ev *IncomingRequestEvent,
) (<-chan *dto.ScrapeResponse, error) {
	request := ev.Request
	request.ExecutionMode = dto.StrategySingle

	chs := make([]chan *dto.ScrapeResponse, len(urls))
	for i := range chs {
		chs[i] = make(chan *dto.ScrapeResponse)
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

		err = ep.eventProvider.FireIncomingRequest(zap.L().Sugar(),
			&IncomingRequestEvent{
				RequestId: uuid.New(),
				Domain:    ev.Domain,
				Request:   request,
				RespCh:    chs[i],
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

func (ep *EventProcessor) handlePubsubMessage(
	ctx context.Context,
	logger *zap.SugaredLogger,
	msg []byte,
	requestId uuid.UUID,
) (*dto.ScrapeResponse, error) {
	resp := dto.ScrapeResponse{}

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

	// TODO(nrydanov): Handle error
	body, err := ep.storage.GetResponse(ctx, requestId)
	if err != nil {
		logger.Errorw("Error while getting response", "error", err)
		return nil, err
	}
	logger.Debug("Handler got response from storage provider")

	return parseResponse(body)
}

func (ep *EventProcessor) getRobotsTxt(
	domain string,
) (*robotstxt.RobotsData, error) {
	robotsUrl := fmt.Sprintf(
		"https://%s/robots.txt",
		domain,
	)
	zap.S().Debugw("Gettings robots.txt from url", "url", robotsUrl)
	resp, err := ep.httpClient.R().
		SetTimeout(config.C.Crawler.RobotsTxtTimeout).
		Get(robotsUrl)
	if err != nil {
		return nil, err
	}

	return robotstxt.FromStatusAndBytes(resp.StatusCode(), resp.Bytes())
}

func (ep *EventProcessor) checkRobotsTxt(
	logger *zap.SugaredLogger,
	robotsData *robotstxt.RobotsData,
	requestUrl string,
	headlessStrategy enum.HeadlessStrategy,
) (bool, error) {
	var path string
	if link, err := url.Parse(requestUrl); err == nil {
		if !link.IsAbs() {
			link, err = url.Parse("http://" + requestUrl)
			if err != nil {
				return false, err
			}
		}
		path = link.Path
	}
	simpleGroup := robotsData.FindGroup(headers.SimpleUserAgent)
	headlessGroup := robotsData.FindGroup(headers.HeadlessUserAgent)

	headlessAllowed := headlessGroup == nil || headlessGroup.Test(path)
	simpleAllowed := simpleGroup == nil || simpleGroup.Test(path)
	switch headlessStrategy {
	case enum.HeadlessStrategySmart:
		return simpleAllowed && headlessAllowed, nil
	case enum.HeadlessStrategyTrue:
		return headlessAllowed, nil
	case enum.HeadlessStrategyFalse:
		return simpleAllowed, nil
	default:
		logger.Fatalw(
			"Unexpected headless strategy",
			"strategy",
			headlessStrategy,
		)
		return false, nil
	}
}
