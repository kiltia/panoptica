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
		return errors.NewStateProviderError(
			"Error while clearing request data",
			nil,
			err,
		)
	}

	requestID, err := ep.state.GetNextRequest(ctx, event.Domain)
	if err != nil {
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
		jsonPayload, merr := json.Marshal(payload)
		if merr != nil {
			return
		}
		key := fmt.Sprintf(
			"%s:%s:%s",
			state.CrawlingPrefix,
			event.RequestID.String(),
			state.RedisResponsePostfix,
		)
		if err := ep.pubsub.Notify(ctx, key, string(jsonPayload)); err != nil {
			logger.Errorw("Error while notifying pubsub", "error", err)
		} else {
			logger.Debug("Sent notification for incoming request handler")
		}
	}()

	var body models.ScrapeRequest

	rawBody, err := ep.state.GetRequestBody(ctx, event.RequestID)
	if err != nil {
		err = errors.NewStateProviderError(
			"Error while getting request body from state",
			nil,
			err,
		)
		return err
	} else {
		logger.Debugw("Request body is retrieved", "body", string(rawBody))
	}

	if err = json.Unmarshal(rawBody, &body); err != nil {
		err = errors.NewStateProviderError(
			"Error while unmarshalling request body",
			nil, err)
		return err
	}

	if err = ep.state.AddActiveRequest(
		ctx,
		body.URL,
	); err != nil {
		err = errors.NewStateProviderError(
			"Error while adding active request to state",
			nil,
			err,
		)
		return err
	}
	defer func() {
		if err := ep.state.DeleteActiveRequest(ctx, body.URL); err != nil {
			logger.Errorw("Failed to delete active request", "error", err)
		}
	}()

	var rawResponse []byte
	rawResponse, err = ep.taskExecutor.PerformRequest(
		ep.state,
		ctx,
		event,
		body,
	)
	if err != nil {
		err = errors.NewTaskExecutorError(
			"Task executor failed to perform request",
			nil,
			err,
		)
		return err
	}

	if err = ep.storage.SaveResponse(ctx, event.RequestID, rawResponse); err != nil {
		err = errors.NewStorageProviderError(
			"Error while saving response to storage",
			nil, err)
		return err
	} else {
		logger.Debug("Response is saved")
	}

	if err = ep.eventProvider.FireScraperResponse(
		logger,
		messaging.ScraperResponseEvent{
			RequestID: event.RequestID,
			Domain:    event.Domain,
		},
	); err != nil {
		err = errors.NewEventProviderError(
			"Error while firing scraper response event to event provider",
			nil, err)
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
	logger.Debugw(
		"Handling incoming request",
	)

	baseRequest := event.Request.GetBaseRequest()
	validateErr := urls.ValidateURL(baseRequest.URL)
	if validateErr != nil {
		return models.ExecutorResponse{
			Responses: []models.ScrapeResponse{
				{
					Error: errors.NewBadRequestError(
						errors.ErrorCodeInvalidUrl,
						validateErr.Error(),
						nil,
					),
				},
			},
		}
	}
	baseRequest.ParsedURL, err = urls.ParseRawURL(baseRequest.URL)
	if err != nil {
		return models.ExecutorResponse{Error: err}
	}

	event.Domain = urls.ExtractDomain(*baseRequest.ParsedURL)

	serialized, err := json.Marshal(event.Request)
	if err != nil {
		return models.ExecutorResponse{Error: err}
	}

	if err := ep.state.SaveRequestBody(
		ctx, event.RequestID, serialized, event.Domain,
	); err != nil {
		return models.ExecutorResponse{Error: err}
	} else {
		logger.Debugw("Request body is saved", "body", string(serialized))
	}

	// NOTE(nrydanov): Has request as side effect in case robots.txt is not
	// skipped
	robots, err := event.Request.GetRobotsTxt(ep.httpClient)
	if err != nil {
		logger.Debugw("Error while getting robots.txt", "error", err)
		return models.ExecutorResponse{Error: err}
	}

	return handlerFunc(
		ep,
		logger,
		ctx,
		event,
		robots,
	)
}
