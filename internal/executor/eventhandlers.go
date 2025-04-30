package internal

import (
	"context"
	"encoding/json"

	"crawler/pkg/dto"
	"crawler/pkg/log"
	"crawler/pkg/util"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func handleCrawlerResponse(
	ctx context.Context,
	state RequestStateProvider,
	eventProvider EventProvider,
	event *CrawlerResponseEvent,
) error {
	logger := log.S.With(
		"request_id",
		event.RequestId,
		"domain",
		event.Domain,
		"event",
		EventTypeCrawlerResponse,
	)
	logger.Debug(
		"Handling crawler response",
	)

	err := state.ClearRequestData(ctx, event.Domain, event.RequestId)
	if err != nil {
		logger.Errorw(
			"Error while clearing request data",
			zap.Error(err),
		)
		return err
	}

	requestId, err := state.GetNextRequest(ctx, event.Domain)
	if err != nil {
		logger.Errorw("Error while getting next request", zap.Error(err))
		return err
	}

	if requestId != "" {
		logger.Debug("Extracted next request ID")
		err := eventProvider.FireCrawlerRequest(logger,
			&CrawlerRequestEvent{
				RequestId: uuid.MustParse(requestId),
				Domain:    event.Domain,
			},
		)
		if err != nil {
			logger.Errorw(
				"Error while firing crawler request",
				zap.Error(err),
			)
			return err
		}
	}

	return nil
}

func handleCrawlerRequest(
	ctx context.Context,
	eventProvider EventProvider,
	state RequestStateProvider,
	storage StorageProvider,
	pubsub PubSubProvider,
	taskExecutor TaskExecutor,
	event *CrawlerRequestEvent,
) error {
	logger := log.S.With(
		"request_id",
		event.RequestId,
		"domain",
		event.Domain,
		"event",
		EventTypeCrawlerRequest,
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
				zap.Error(err),
			)
			return
		}
		err = pubsub.Notify(ctx, event.RequestId, string(jsonPayload))
		if err != nil {
			logger.Errorw(
				"Error while notifying pubsub",
				zap.Error(err),
			)
		} else {
			logger.Debug("Sent notification for incoming request handler")
		}
	}()

	var body dto.ParseRequest

	rawBody, err := state.GetRequestBody(ctx, event.RequestId)
	if err != nil {
		logger.Errorw("Error while getting body", zap.Error(err))
		return err
	}

	err = json.Unmarshal(rawBody, &body)
	if err != nil {
		logger.Errorw(
			"Error while unmarshalling body",
			zap.Error(err),
		)
		return err
	}

	err = state.AddActiveRequest(
		ctx,
		body.Url,
	)
	if err != nil {
		logger.Errorw(
			"Error while adding active request",
			zap.Error(err),
		)
		return err
	}
	defer func() {
		err := state.DeleteActiveRequest(ctx, body.Url)
		if err != nil {
			log.S.Errorw("Failed to delete active request", zap.Error(err))
		}
	}()

	resp, err := taskExecutor.PerformRequest(
		state,
		ctx,
		event,
		body,
	)
	if err != nil {
		logger.Errorw(
			"Task executor failed to perform request",
			zap.Error(err),
		)
		return err
	}

	rawResponse, err := json.Marshal(resp.RawBody)
	if err != nil {
		logger.Errorw("Error while marshalling response", zap.Error(err))
	}
	err = storage.SaveResponse(ctx, event.RequestId, rawResponse)
	if err != nil {
		logger.Errorw("Error while saving response", zap.Error(err))
		return err
	} else {
		logger.Debug("Response is saved")
	}

	err = eventProvider.FireCrawlerResponse(logger, &CrawlerResponseEvent{
		RequestId: event.RequestId,
		Domain:    event.Domain,
	})
	if err != nil {
		logger.Errorw(
			"Error while firing crawler response event",
			zap.Error(err),
		)
		return err
	}

	return nil
}

func handleIncomingRequest(
	ctx context.Context,
	state RequestStateProvider,
	eventProvider EventProvider,
	pubsub PubSubProvider,
	storage StorageProvider,
	event *IncomingRequestEvent,
	handlerFunc ExecutionHandler,
) error {
	url := event.Request.Url
	domain, err := util.GetDomain(url)
	logger := log.S.With(
		"request_id",
		event.RequestId,
		"domain",
		domain,
		"event",
		EventTypeIncomingRequest,
	)
	logger.Debug(
		"Handling incoming request",
	)

	event.Domain = domain
	if err != nil {
		return err
	}

	serialized, err := json.Marshal(event.Request)
	if err != nil {
		return err
	}
	err = state.SaveRequestBody(
		ctx,
		event.RequestId,
		serialized,
		domain,
	)
	if err != nil {
		logger.Errorw(
			"Failed to save request body",
			zap.Error(err),
		)
		return err
	}

	var ev CrawlerRequestEvent
	ev.AddExternalData(event)

	locked, err := state.TryLockDomain(
		ctx,
		domain,
		event.RequestId,
	)
	if err != nil {
		logger.Errorw(
			"Got an error while trying to lock domain",
			zap.Error(err),
		)
	}

	if locked || event.BypassLock {
		err = eventProvider.FireCrawlerRequest(logger, &ev)
		if err != nil {
			logger.Errorw("Error while firing crawler request", zap.Error(err))
			return err
		}
	} else {
		err = state.AddPendingRequests(ctx, []uuid.UUID{event.RequestId}, domain)
		if err != nil {
			return err
		}
	}

	return handlerFunc(
		logger,
		ctx,
		event,
		state,
		eventProvider,
		pubsub,
		storage,
		domain,
	)
}
