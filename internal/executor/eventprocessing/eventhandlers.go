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

	var err *errors.CrawlerError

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

	rawBody, cerr := ep.state.GetRequestBody(ctx, event.RequestID)
	if cerr != nil {
		logger.Errorw("Error while getting body", "error", err)
		err = errors.NewStateProviderError(
			"Error while getting body",
			nil,
			cerr,
		)
		return err
	} else {
		logger.Debugw("Request body is retrieved", "body", string(rawBody))
	}

	if cerr := json.Unmarshal(rawBody, &body); cerr != nil {
		logger.Errorw("Error while unmarshalling body", "error", cerr)
		err = errors.NewStateProviderError(
			"Error while unmarshalling body",
			nil,
			cerr,
		)
		return err
	}

	if cerr := ep.state.AddActiveRequest(
		ctx,
		body.URL,
	); cerr != nil {
		logger.Errorw("Error while adding active request", "error", cerr)
		err = errors.NewStateProviderError(
			"Error while adding active request",
			nil,
			cerr,
		)
		return err
	}
	defer func() {
		if cerr := ep.state.DeleteActiveRequest(ctx, body.URL); cerr != nil {
			logger.Errorw("Failed to delete active request", "error", cerr)
		}
	}()

	rawResponse, cerr := ep.taskExecutor.PerformRequest(
		ep.state,
		ctx,
		event,
		body,
	)
	if cerr != nil {
		err = errors.NewExecutorError(
			"Task executor failed to perform request",
			nil,
			cerr,
		)
		return err
	}

	if err := ep.storage.SaveResponse(ctx, event.RequestID, rawResponse); err != nil {
		logger.Errorw("Error while saving response", "error", err)
		err = errors.NewStorageProviderError(
			"Error while saving response",
			nil,
			err,
		)
		return err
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
		err = errors.NewEventProviderError(
			"Error while firing scraper response event",
			nil,
			err,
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
	logger.Debugw(
		"Handling incoming request",
	)

	baseRequest := event.Request.GetBaseRequest()
	validateErr := urls.ValidateURL(baseRequest.URL)
	if validateErr != nil {
		return models.ExecutorResponse{Error: errors.NewBadRequestError(
			errors.ErrorCodeInvalidUrl,
			validateErr.Reason,
			nil,
		)}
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

	if cerr := ep.state.SaveRequestBody(
		ctx, event.RequestID, serialized, event.Domain,
	); cerr != nil {
		logger.Errorw("Failed to save request body", "error", cerr)
		return models.ExecutorResponse{Error: cerr}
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
