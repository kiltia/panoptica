package internal

import (
	"context"
	"encoding/json"
	"fmt"

	"crawler/internal/executor/state"
	"crawler/pkg/dto"
	"crawler/pkg/util"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (eh *EventProcessor) handleCrawlerResponse(
	ctx context.Context,
	event *CrawlerResponseEvent,
) error {
	logger := zap.S().With(
		"request_id", event.RequestId.String(),
		"domain", event.Domain,
		"event", string(EventTypeCrawlerResponse),
	)
	logger.Debug(
		"Handling crawler response",
	)

	err := eh.state.ClearRequestData(ctx, event.Domain, event.RequestId)
	if err != nil {
		logger.Error(
			"Error while clearing request data",
			zap.Error(err),
		)
		return err
	}

	requestId, err := eh.state.GetNextRequest(ctx, event.Domain)
	if err != nil {
		logger.Error("Error while getting next request", zap.Error(err))
		return err
	}

	if requestId != uuid.Nil {
		logger.Debug("Extracted next request ID")
		err := eh.eventProvider.FireCrawlerRequest(logger,
			&CrawlerRequestEvent{
				RequestId: requestId,
				Domain:    event.Domain,
			},
		)
		if err != nil {
			logger.Error(
				"Error while firing crawler request",
				zap.Error(err),
			)
			return err
		}
	}

	return nil
}

func (eh *EventProcessor) handleCrawlerRequest(
	ctx context.Context,
	event *CrawlerRequestEvent,
) error {
	logger := zap.S().With(
		"request_id", event.RequestId.String(),
		"domain", event.Domain,
		"event", string(EventTypeCrawlerRequest),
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
			logger.Error(
				"Error while marshalling error payload",
				zap.Error(err),
			)
			return
		}
		key := fmt.Sprintf(
			"%s:%s:%s",
			state.RedisPrefix,
			event.RequestId.String(),
			state.RedisResponsePostfix,
		)
		err = eh.pubsub.Notify(ctx, key, string(jsonPayload))
		if err != nil {
			logger.Error(
				"Error while notifying pubsub",
				zap.Error(err),
			)
		} else {
			logger.Debug("Sent notification for incoming request handler")
		}
	}()

	var body dto.ParseRequest

	rawBody, err := eh.state.GetRequestBody(ctx, event.RequestId)
	if err != nil {
		logger.Error("Error while getting body", zap.Error(err))
		return err
	}

	err = json.Unmarshal(rawBody, &body)
	if err != nil {
		logger.Error(
			"Error while unmarshalling body",
			zap.Error(err),
		)
		return err
	}

	err = eh.state.AddActiveRequest(
		ctx,
		body.Url,
	)
	if err != nil {
		logger.Error(
			"Error while adding active request",
			zap.Error(err),
		)
		return err
	}
	defer func() {
		err := eh.state.DeleteActiveRequest(ctx, body.Url)
		if err != nil {
			zap.S().Errorw("Failed to delete active request", "error", err)
		}
	}()

	resp, err := eh.taskExecutor.PerformRequest(
		eh.state,
		ctx,
		event,
		body,
	)
	if err != nil {
		logger.Error(
			"Task executor failed to perform request",
			zap.Error(err),
		)
		return err
	}

	rawResponse, err := json.Marshal(resp.RawBody)
	if err != nil {
		logger.Error("Error while marshalling response", zap.Error(err))
	}
	err = eh.storage.SaveResponse(ctx, event.RequestId, rawResponse)
	if err != nil {
		logger.Error("Error while saving response", zap.Error(err))
		return err
	} else {
		logger.Debug("Response is saved")
	}

	err = eh.eventProvider.FireCrawlerResponse(logger, &CrawlerResponseEvent{
		RequestId: event.RequestId,
		Domain:    event.Domain,
	})
	if err != nil {
		logger.Error(
			"Error while firing crawler response event",
			zap.Error(err),
		)
		return err
	}

	return nil
}

func (eh *EventProcessor) handleIncomingRequest(
	ctx context.Context,
	event *IncomingRequestEvent,
	handlerFunc ExecutionHandler,
) error {
	url := event.Request.Url
	domain, err := util.GetDomain(url)
	if err != nil {
		return err
	}
	logger := zap.S().With(
		"request_id", event.RequestId.String(),
		"domain", domain,
		"event", string(EventTypeIncomingRequest),
	)
	logger.Debug(
		"Handling incoming request",
	)

	event.Domain = domain

	serialized, err := json.Marshal(event.Request)
	if err != nil {
		return err
	}

	if err := eh.state.SaveRequestBody(
		ctx, event.RequestId, serialized, domain,
	); err != nil {
		logger.Errorw("Failed to save request body", zap.Error(err))
		return err
	} else {
		logger.Debug("Request body is saved")
	}

	var ev CrawlerRequestEvent
	ev.AddExternalData(event)

	locked, err := eh.state.TryLockDomain(
		ctx,
		domain,
		event.RequestId,
	)
	if err != nil {
		logger.Errorw(
			"Got an error while trying to lock domain",
			zap.Error(err),
		)
	} else {
		logger.Debug("Domain is locked")
	}

	if locked || event.BypassLock {
		if err := eh.eventProvider.FireCrawlerRequest(logger, &ev); err != nil {
			logger.Errorw("Failed to fire crawler request", zap.Error(err))
			return err
		} else {
			logger.Debug("Fired new crawler request")
		}
	} else {
		if err := eh.state.AddPendingRequests(ctx, []uuid.UUID{event.RequestId}, domain); err != nil {
			logger.Errorw("Failed to add pending requests", zap.Error(err))
			return err
		} else {
			logger.Debug("Added URL to list of pending URLs for domain")
		}
	}

	return handlerFunc(
		logger,
		ctx,
		event,
		eh.state,
		eh.eventProvider,
		eh.pubsub,
		eh.storage,
		domain,
	)
}
