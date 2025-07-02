package eventprocessing

import (
	"context"
	"encoding/json"
	"fmt"

	"crawler/internal/executor/messaging"
	"crawler/internal/executor/state"
	"crawler/pkg/models"
	"crawler/pkg/urls"

	"github.com/google/uuid"
	"github.com/temoto/robotstxt"
	"go.uber.org/zap"
)

func (ep *EventProcessor) handleScraperResponse(
	ctx context.Context,
	event messaging.ScraperResponseEvent,
) error {
	logger := zap.S().With(
		"request_id", event.RequestID.String(),
		"domain", event.Domain,
	)
	logger.Debug("Handling crawler response")

	err := ep.state.ClearRequestData(ctx, event.Domain, event.RequestID)
	if err != nil {
		logger.Errorw(
			"Error while clearing request data",
			"error", err,
		)
		return err
	}

	requestID, err := ep.state.GetNextRequest(ctx, event.Domain)
	if err != nil {
		logger.Errorw("Error while getting next request", "error", err)
		return err
	}

	if requestID != uuid.Nil {
		logger.Debug("Extracted next request ID")
		err := ep.eventProvider.FireScraperRequest(logger,
			messaging.ScraperRequestEvent{
				RequestID: requestID,
				Domain:    event.Domain,
			},
		)
		if err != nil {
			logger.Errorw(
				"Error while firing crawler request",
				"error", err,
			)
			return err
		}
	}

	return nil
}

func (ep *EventProcessor) handleScraperRequest(
	ctx context.Context,
	event messaging.ScraperRequestEvent,
) error {
	logger := zap.S().With(
		"request_id", event.RequestID.String(),
		"domain", event.Domain,
	)
	logger.Debug(
		"Handling crawler request",
	)

	var err error

	defer func() {
		payload := map[string]any{
			"error": err,
		}
		jsonPayload, err := json.Marshal(payload)
		if err != nil {
			logger.Errorw(
				"Error while marshalling error payload",
				"error", err,
			)
			return
		}
		key := fmt.Sprintf(
			"%s:%s:%s",
			state.CrawlingPrefix,
			event.RequestID.String(),
			state.RedisResponsePostfix,
		)
		err = ep.pubsub.Notify(ctx, key, string(jsonPayload))
		if err != nil {
			logger.Errorw(
				"Error while notifying pubsub",
				"error", err,
			)
		} else {
			logger.Debug("Sent notification for incoming request handler")
		}
	}()

	var body models.ScrapeRequest

	rawBody, err := ep.state.GetRequestBody(ctx, event.RequestID)
	if err != nil {
		logger.Errorw("Error while getting body", "error", err)
		return err
	}

	err = json.Unmarshal(rawBody, &body)
	if err != nil {
		logger.Errorw(
			"Error while unmarshalling body",
			"error", err,
		)
		return err
	}

	err = ep.state.AddActiveRequest(
		ctx,
		body.Url,
	)
	if err != nil {
		logger.Errorw(
			"Error while adding active request",
			"error", err,
		)
		return err
	}
	defer func() {
		err := ep.state.DeleteActiveRequest(ctx, body.Url)
		if err != nil {
			logger.Errorw("Failed to delete active request", "error", err)
		}
	}()

	resp, err := ep.taskExecutor.PerformRequest(
		ep.state,
		ctx,
		event,
		body,
	)
	if err != nil {
		logger.Errorw(
			"Task executor failed to perform request",
			"error", err,
		)
		return err
	}

	rawResponse, err := json.Marshal(resp)
	if err != nil {
		logger.Errorw("Error while marshalling response", "error", err)
	}
	err = ep.storage.SaveResponse(ctx, event.RequestID, rawResponse)
	if err != nil {
		logger.Errorw("Error while saving response", "error", err)
		return err
	} else {
		logger.Debug("Response is saved")
	}

	err = ep.eventProvider.FireScraperResponse(
		logger,
		messaging.ScraperResponseEvent{
			RequestID: event.RequestID,
			Domain:    event.Domain,
		},
	)
	if err != nil {
		logger.Errorw(
			"Error while firing crawler response event",
			"error", err,
		)
		return err
	}

	return nil
}

func (ep *EventProcessor) handleIncomingRequest(
	ctx context.Context,
	event messaging.IncomingRequestEvent,
	logger *zap.SugaredLogger,
	handlerFunc ExecutionHandler,
) models.ExecutorResponse {
	var err error
	logger.Debug(
		"Handling incoming request",
	)

	url := event.Request.Url
	// NOTE(nrydanov): Request patch actions
	{
		event.Domain, err = urls.GetDomain(url)
		if err != nil {
			return models.ExecutorResponse{Error: err}
		}
		// NOTE(nrydanov): Robots.txt will be checked on Executor side, no need to check it in request.
		event.Request.SkipRobotsCheck = true
	}

	serialized, err := json.Marshal(event.Request)
	if err != nil {
		return models.ExecutorResponse{Error: err}
	}

	if err := ep.state.SaveRequestBody(
		ctx, event.RequestID, serialized, event.Domain,
	); err != nil {
		logger.Errorw("Failed to save request body", "error", err)
		return models.ExecutorResponse{Error: err}
	} else {
		logger.Debug("Request body is saved")
	}

	var robots *robotstxt.RobotsData
	if event.Request.SkipRobotsCheck {
		robots = &robotstxt.RobotsData{}
	} else {
		robots, err = ep.getRobotsTxt(event.Domain)
		if err != nil {
			logger.Debugw("Error while getting robots.txt", "error", err)
			robots = &robotstxt.RobotsData{}
		}
	}

	return handlerFunc(
		ep,
		logger,
		ctx,
		event,
		robots,
	)
}
