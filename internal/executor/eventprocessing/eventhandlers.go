package eventprocessing

import (
	"context"
	"encoding/json"
	"fmt"

	"crawler/internal/executor/messaging"
	"crawler/internal/executor/state"
	"crawler/pkg/errors"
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
		return errors.NewStateProviderError(
			"Error while clearing request data",
			nil,
			err,
		)
	}

	requestID, err := ep.state.GetNextRequest(ctx, event.Domain)
	if err != nil {
		logger.Errorw("Error while getting next request", "error", err)
		return errors.NewStateProviderError(
			"Error while getting next request",
			nil,
			err,
		)
	}

	if requestID != uuid.Nil {
		logger.Debug("Extracted next request ID")
		if err := ep.eventProvider.FireScraperRequest(logger,
			messaging.ScraperRequestEvent{
				RequestID: requestID,
				Domain:    event.Domain,
			},
		); err != nil {
			logger.Errorw(
				"Error while firing crawler request",
				"error", err,
			)
			return errors.NewEventProviderError(
				"Error while firing crawler request",
				nil,
				err,
			)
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
		jsonPayload, cerr := json.Marshal(payload)
		if cerr != nil {
			logger.Errorw(
				"Error while marshalling error payload",
				"error", cerr,
			)
			return
		}
		key := fmt.Sprintf(
			"%s:%s:%s",
			state.CrawlingPrefix,
			event.RequestID.String(),
			state.RedisResponsePostfix,
		)
		if cerr := ep.pubsub.Notify(ctx, key, string(jsonPayload)); cerr != nil {
			logger.Errorw("Error while notifying pubsub", "error", cerr)
		} else {
			logger.Debug("Sent notification for incoming request handler")
		}
	}()

	var body models.ScrapeRequest

	rawBody, err := ep.state.GetRequestBody(ctx, event.RequestID)
	if err != nil {
		logger.Errorw("Error while getting body", "error", err)
		return errors.NewStateProviderError(
			"Error while getting body",
			nil,
			err,
		)
	}

	if cerr := json.Unmarshal(rawBody, &body); cerr != nil {
		logger.Errorw("Error while unmarshalling body", "error", cerr)
		return errors.NewStateProviderError(
			"Error while unmarshalling body",
			nil,
			cerr,
		)
	}

	if cerr := ep.state.AddActiveRequest(
		ctx,
		body.URL,
	); cerr != nil {
		logger.Errorw("Error while adding active request", "error", cerr)
		return errors.NewStateProviderError(
			"Error while adding active request",
			nil,
			cerr,
		)
	}
	defer func() {
		if cerr := ep.state.DeleteActiveRequest(ctx, body.URL); cerr != nil {
			logger.Errorw("Failed to delete active request", "error", cerr)
		}
	}()

	resp, err := ep.taskExecutor.PerformRequest(
		ep.state,
		ctx,
		event,
		body,
	)
	if err != nil {
		return errors.NewExecutorError(
			"Task executor failed to perform request",
			nil,
			err,
		)
	}

	rawResponse, err := json.Marshal(resp)
	if err != nil {
		logger.Errorw("Error while marshalling response", "error", err)
		return errors.NewUnexpectedError(
			"Error while marshalling response",
			nil,
			err,
		)
	}
	if err := ep.storage.SaveResponse(ctx, event.RequestID, rawResponse); err != nil {
		logger.Errorw("Error while saving response", "error", err)
		return errors.NewStorageProviderError(
			"Error while saving response",
			nil,
			err,
		)
	} else {
		logger.Debug("Response is saved")
	}

	if err := ep.eventProvider.FireScraperResponse(
		logger,
		messaging.ScraperResponseEvent{
			RequestID: event.RequestID,
			Domain:    event.Domain,
		},
	); err != nil {
		logger.Errorw(
			"Error while firing crawler response event",
			"error", err,
		)
		return errors.NewEventProviderError(
			"Error while firing crawler response event",
			nil,
			err,
		)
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

	// NOTE(nrydanov): Request patch actions
	{
		parsedURL, parseErr := urls.ParseRawURL(event.Request.URL)
		if parseErr != nil {
			return models.ExecutorResponse{
				Error: errors.NewUnexpectedError(
					"Unable to parse request URL",
					nil,
					parseErr,
				),
			}
		}
		event.Domain = urls.GetDomain(*parsedURL)
		// NOTE(nrydanov): Robots.txt will be checked on Executor side, no need to check it in request.
		event.Request.SkipRobotsCheck = true
	}

	serialized, err := json.Marshal(event.Request)
	if err != nil {
		return models.ExecutorResponse{Error: err}
	}

	if cerr := ep.state.SaveRequestBody(
		ctx, event.RequestID, serialized, event.Domain,
	); cerr != nil {
		logger.Errorw("Failed to save request body", "error", cerr)
		return models.ExecutorResponse{Error: cerr}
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
