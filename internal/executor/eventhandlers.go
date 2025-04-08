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
		logger.Error("Error while clearing request data")
		return err
	}

	requestId, err := state.GetNextRequest(ctx, event.Domain)
	if err != nil {
		logger.Error("Error while getting next request")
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
			logger.Error("Error while firing crawler request")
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

	var body dto.ParseRequest

	rawBody, err := state.GetRequestBody(ctx, event.RequestId)
	if err != nil {
		logger.Error("Error while getting body")
		return err
	}

	err = json.Unmarshal(rawBody, &body)
	if err != nil {
		logger.Error("Error while unmarshalling body")
		return err
	}

	err = state.AddActiveRequest(
		ctx,
		body.Url,
	)
	if err != nil {
		logger.Error("Error while adding active request")
		return err
	}

	resp, err := taskExecutor.PerformRequest(
		state,
		ctx,
		event,
		body,
	)
	if err != nil {
		logger.Error("Task executor failed to perform request", zap.Error(err))
		return err
	}

	err = state.DeleteActiveRequest(ctx, body.Url)
	if err != nil {
		logger.Error("Error while deleting active request")
		return err
	}

	rawResponse, err := json.Marshal(resp.RawBody)
	if err != nil {
		logger.Error("Error while marshalling response")
	}
	err = storage.SaveResponse(ctx, event.RequestId, rawResponse)
	if err != nil {
		logger.Error("Error while saving response", err)
		return err
	} else {
		logger.Debug("Response is saved")
	}

	err = eventProvider.FireCrawlerResponse(logger, &CrawlerResponseEvent{
		RequestId: event.RequestId,
		Domain:    event.Domain,
	})
	if err != nil {
		logger.Error("Error while firing crawler response event")
		return err
	}

	err = pubsub.Notify(ctx, event.RequestId)
	if err != nil {
		logger.Error("Error while notifying pubsub")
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
		logger.Debugw("Failed to save request body", "err", err)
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
		logger.Error("Got an error while trying to lock domain")
	}

	if locked || event.BypassLock {
		err = eventProvider.FireCrawlerRequest(logger, &ev)
		if err != nil {
			logger.Error("Error while firing crawler request")
			return err
		}
	} else {
		err = state.AddPendingRequests(ctx, []uuid.UUID{event.RequestId}, domain)
		if err != nil {
			return err
		}
	}

	handlerFunc(
		logger,
		ctx,
		event,
		state,
		eventProvider,
		pubsub,
		storage,
		domain,
	)

	return nil
}
