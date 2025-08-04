package eventprocessing

import (
	"context"
	"fmt"

	"github.com/goccy/go-json"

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
		return errors.New(
			errors.ErrorTypeComponent,
			"clearing request data",
			errors.WithInner(err),
			errors.WithErrorCode(errors.ErrorCodeEventProviderError),
		)
	}

	requestID, err := ep.state.GetNextRequest(ctx, event.Domain)
	if err != nil {
		return errors.New(
			errors.ErrorTypeComponent,
			"getting next request",
			errors.WithInner(err),
			errors.WithErrorCode(errors.ErrorCodeStateProviderError),
		)
	}

	if requestID != uuid.Nil {
		logger.Debug("Extracted next request ID")
		if err := ep.eventProvider.Fire(logger,
			messaging.ScraperRequestEvent{
				RequestID: requestID,
				Domain:    event.Domain,
			},
		); err != nil {
			return errors.New(
				errors.ErrorTypeComponent,
				"firing crawler request",
				errors.WithInner(err),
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
			logger.Errorw("notifying pubsub", "error", err)
		} else {
			logger.Debug("Sent notification for incoming request handler")
		}
	}()

	var body models.ScrapeRequest

	rawBody, err := ep.state.GetRequestBody(ctx, event.RequestID)
	if err != nil {
		err = errors.New(
			errors.ErrorTypeComponent,
			"getting request body from state",
			errors.WithInner(err),
		)
		return err
	} else {
		zap.S().Debugw("Request body is retrieved", "body_size", len(rawBody),
			"request_id", event.RequestID.String(),
			"domain", event.Domain)
	}

	if err = json.Unmarshal(rawBody, &body); err != nil {
		err = errors.New(
			errors.ErrorTypeComponent,
			"unmarshalling request body",
			errors.WithInner(err),
			errors.WithErrorCode(errors.ErrorCodeStateProviderError),
		)
		return err
	}

	if err = ep.state.AddActiveRequest(
		ctx,
		body.URL,
	); err != nil {
		err = errors.New(
			errors.ErrorTypeComponent,
			"adding active request to state",
			errors.WithInner(err),
			errors.WithErrorCode(errors.ErrorCodeStateProviderError),
		)
		return err
	}
	defer func() {
		if err := ep.state.DeleteActiveRequest(ctx, body.URL); err != nil {
			zap.S().Error("deleting active request from state", "error", err)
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
		err = errors.New(
			errors.ErrorTypeComponent,
			"task executor performing request",
			errors.WithInner(err),
			errors.WithErrorCode(errors.ErrorCodeTaskExecutorError),
		)
		return err
	}

	if err = ep.storage.SaveResponse(ctx, event.RequestID, rawResponse); err != nil {
		err = errors.New(
			errors.ErrorTypeComponent,
			"saving response to storage",
			errors.WithInner(err),
			errors.WithErrorCode(errors.ErrorCodeStorageError),
		)
		return err
	} else {
		logger.Debug("Response is saved")
	}

	if err = ep.eventProvider.Fire(
		logger,
		messaging.ScraperResponseEvent{
			RequestID: event.RequestID,
			Domain:    event.Domain,
		},
	); err != nil {
		err = errors.New(
			errors.ErrorTypeComponent,
			"firing scraper response event to event provider",
			errors.WithInner(err),
			errors.WithErrorCode(errors.ErrorCodeEventProviderError),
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
		return models.ExecutorResponse{
			Responses: []models.ScrapeResponse{
				{
					Error: errors.New(
						errors.ErrorTypeBadRequest,
						fmt.Sprintf("validating URL: %s", validateErr.Error()),
						errors.WithErrorCode(errors.ErrorCodeInvalidUrl),
						errors.WithInner(validateErr),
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
		logger.Debugw("Request body is saved", "body_size", len(serialized))
	}

	robots := ep.fetchRobotsTxt(event.Request, logger)

	return handlerFunc(
		ep,
		logger,
		ctx,
		ep.config,
		event,
		robots,
	)
}

func (ep *EventProcessor) fetchRobotsTxt(
	request models.Request,
	logger *zap.SugaredLogger,
) *robotstxt.RobotsData {
	if request.ShouldSkipRobotsCheck() {
		return &robotstxt.RobotsData{}
	}

	var resp []byte
	var status int
	var err error

	// Try https first, then http as fallback
	for _, robotsURL := range request.GetRobotsTxtURLs() {
		r, reqErr := ep.httpClient.R().Get(robotsURL)
		if reqErr != nil {
			continue
		}
		resp = r.Bytes()
		status = r.StatusCode()
		err = nil
		break
	}

	if err != nil {
		logger.Debugw("getting robots.txt", "error", err)
		return &robotstxt.RobotsData{}
	}

	robots, err := robotstxt.FromStatusAndBytes(status, resp)
	if err != nil {
		logger.Debugw("parsing robots.txt", "error", err)
		return &robotstxt.RobotsData{}
	}

	return robots
}
