package eventprocessing

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"crawler/internal/executor/messaging"
	"crawler/internal/executor/state"
	"crawler/internal/executor/taskexecutor"
	"crawler/pkg/errors"
	"crawler/pkg/executor"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"

	"github.com/google/uuid"
	"github.com/temoto/robotstxt"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

func (ep *EventProcessor) handleScraperResponse(
	ctx context.Context,
	event *messaging.ScraperResponseEvent,
) error {
	if err := ep.scraperResponseSema.Acquire(ctx, 1); err != nil {
		return err
	}
	defer ep.scraperResponseSema.Release(1)

	otelzap.Ctx(ctx).Debug("Handling crawler response")

	if err := ep.state.ClearRequestData(ctx, event.Domain, event.RequestID); err != nil {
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
		otelzap.Ctx(ctx).Debug("Extracted next request ID")
		if err := ep.eventProvider.Fire(ctx,
			&messaging.ScraperRequestEvent{
				BaseEvent: messaging.BaseEvent{
					RequestID: requestID,
					Domain:    event.Domain,
				},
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

func (ep *EventProcessor) testHeadless(
	ctx context.Context,
	request scraper.ScrapeRequest,
) (bool, error) {
	headlessNeeded := false

	request.HeadlessMode = scraper.ModeSimple

	body, err := ep.taskExecutor.ExecuteRequest(
		ctx,
		ep.config.TaskExecutor.SimpleAddress,
		request,
	)
	if err != nil {
		return false, fmt.Errorf("executing request: %w", err)
	}
	resp, err := ep.taskExecutor.DecodeResponse(ctx, body)
	if err != nil {
		return false, fmt.Errorf("decoding response: %w", err)
	}

	if resp.Error != nil && resp.Error.HeadlessNeeded {
		zap.S().Debug("Response body requires headless")
		headlessNeeded = true
	} else {
		parsedUrl, err := urls.ParseRawURL(resp.FinalURL)
		if err != nil {
			return false, fmt.Errorf("parsing final url: %w", err)
		}
		headlessNeeded, err = ep.discoverer.IsHeadlessNeeded(
			resp.HtmlData.Urls,
			parsedUrl,
		)
		if err != nil {
			return false, fmt.Errorf("checking headless with discoverer: %w", err)
		}
	}
	return headlessNeeded, nil
}

func (ep *EventProcessor) PerformRequest(
	ctx context.Context,
	r messaging.ScraperRequestEvent,
	body scraper.ScrapeRequest,
) ([]byte, error) {
	execCfg := ep.config
	domain := r.Domain

	go taskexecutor.StartHeartbeat(
		ctx,
		1*time.Second,
		ep.state,
		domain,
	)

	var headlessNeeded bool

	switch body.HeadlessMode {
	case scraper.ModeSimple:
		headlessNeeded = false

	case scraper.ModeHeadless:
		headlessNeeded = true

	case scraper.ModeSmart:
		var err error
		ctx, cancel := context.WithTimeout(
			ctx,
			execCfg.TaskExecutor.HeadlessTimeout,
		)
		defer cancel()
		headlessNeeded, err = ep.testHeadless(ctx, body)
		if err != nil {
			return nil, fmt.Errorf("testing headless: %w", err)
		}
	default:
		headlessNeeded = false
	}

	var waitTime time.Duration
	var addr string
	var timeout time.Duration
	if headlessNeeded {
		waitTime = r.HeadlessWait
		addr = execCfg.TaskExecutor.HeadlessAddress
		timeout = execCfg.TaskExecutor.HeadlessTimeout
	} else {
		waitTime = r.SimpleWait
		addr = execCfg.TaskExecutor.SimpleAddress
		timeout = execCfg.TaskExecutor.SimpleTimeout
	}

	<-time.After(waitTime * time.Second)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return ep.taskExecutor.ExecuteRequest(
		ctx,
		addr,
		body,
	)
}

func (ep *EventProcessor) handleScraperRequest(
	ctx context.Context,
	event *messaging.ScraperRequestEvent,
) error {
	if err := ep.scraperRequestSema.Acquire(ctx, 1); err != nil {
		return err
	}
	defer ep.scraperRequestSema.Release(1)

	otelzap.Ctx(ctx).Debug("Handling crawler request")

	var opErr *errors.CrawlerError
	defer func() {
		payload := map[string]any{
			"error": opErr,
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
			otelzap.S().Ctx(ctx).Errorw("notifying pubsub", "error", err)
		} else {
			otelzap.Ctx(ctx).Debug("Sent notification for incoming request handler")
		}
	}()

	var request scraper.ScrapeRequest

	rawBody, err := ep.state.GetRequestBody(ctx, event.RequestID)
	if err != nil {
		opErr = errors.New(
			errors.ErrorTypeComponent,
			fmt.Sprintf("getting request body from state: %s", err.Error()),
		)
		return nil
	} else {
		otelzap.S().Ctx(ctx).Debugw(
			"Request body is retrieved",
			"body_size", len(rawBody),
		)
	}

	if err := json.Unmarshal(rawBody, &request); err != nil {
		opErr = errors.New(
			errors.ErrorTypeComponent,
			fmt.Sprintf("unmarshalling request body: %s", err.Error()),
			errors.WithErrorCode(errors.ErrorCodeStateProviderError),
		)
		return nil
	}

	if err := ep.state.AddActiveRequest(
		ctx,
		request.URL,
	); err != nil {
		opErr = errors.New(
			errors.ErrorTypeComponent,
			fmt.Sprintf("adding active request to state: %s", err.Error()),
			errors.WithErrorCode(errors.ErrorCodeStateProviderError),
		)
		return nil
	}
	defer func() {
		if err := ep.state.DeleteActiveRequest(ctx, request.URL); err != nil {
			otelzap.S().
				Ctx(ctx).
				Errorw("deleting active request from state", "error", err)
		}
	}()

	rawResponse, err := func() ([]byte, error) {
		defer func() {
			err := ep.state.ReleaseLock(
				ctx,
				event.Domain,
				event.RequestID,
			)
			if err != nil {
				zap.S().Error("releasing lock", "error", err)
			}
		}()

		return ep.PerformRequest(
			ctx,
			*event,
			request,
		)
	}()
	if err != nil {
		opErr = errors.New(
			errors.ErrorTypeComponent,
			fmt.Sprintf("task executor performing request: %s", err.Error()),
			errors.WithErrorCode(errors.ErrorCodeTaskExecutorError),
		)
		return nil
	}

	if err := ep.storage.SaveResponse(ctx, event.RequestID, rawResponse); err != nil {
		opErr = errors.New(
			errors.ErrorTypeComponent,
			fmt.Sprintf("saving response to storage: %s", err.Error()),
			errors.WithErrorCode(errors.ErrorCodeStorageError),
		)
		return nil
	} else {
		otelzap.S().Ctx(ctx).Debugw("Response is saved")
	}

	if err := ep.eventProvider.Fire(
		ctx,
		&messaging.ScraperResponseEvent{
			BaseEvent: messaging.BaseEvent{
				RequestID: event.RequestID,
				Domain:    event.Domain,
				Context:   event.Context,
			},
		},
	); err != nil {
		opErr = errors.New(
			errors.ErrorTypeComponent,
			fmt.Sprintf(
				"firing scraper response event to event provider: %s",
				err.Error(),
			),
			errors.WithErrorCode(errors.ErrorCodeEventProviderError),
		)
		return nil
	}

	return nil
}

func (ep *EventProcessor) handleIncomingRequest(
	ctx context.Context,
	event *messaging.IncomingRequestEvent,
) error {
	var err error
	otelzap.Ctx(ctx).Debug("Handling incoming request")
	var r executor.ExecutorResponse
	defer func() {
		event.CallbackCh <- r
		close(event.CallbackCh)
	}()

	baseRequest := event.Request.GetBaseRequest()
	baseRequest.ParsedURL, err = urls.ParseRawURL(baseRequest.URL)
	if err != nil {
		r = executor.ExecutorResponse{Error: errors.New(errors.ErrorTypeUnexpected, "parsing input url", errors.WithInner(err))}
		return nil
	}

	event.Domain = urls.ExtractDomain(*baseRequest.ParsedURL)

	serialized, err := json.Marshal(event.Request)
	if err != nil {
		r = executor.ExecutorResponse{Error: errors.New(errors.ErrorTypeUnexpected, "marshalling request", errors.WithInner(err))}
		return nil
	}

	if err := ep.state.SaveRequestBody(
		ctx, event.RequestID, serialized, event.Domain,
	); err != nil {
		r = executor.ExecutorResponse{Error: errors.New(errors.ErrorTypeComponent, "saving request body", errors.WithInner(err))}
		return nil
	} else {
		otelzap.S().Ctx(ctx).Debugw("Request body is saved", "body_size", len(serialized))
	}

	robots := &robotstxt.RobotsData{}
	handlerFunc, err := GetExecutionHandler(event.Request)
	if err != nil {
		r = executor.ExecutorResponse{
			Error: errors.New(errors.ErrorTypeUnexpected, "getting execution handler", errors.WithInner(err)),
		}
		return nil
	}

	strat, err := func() (URLSelectionStrategy, error) {
		switch event.Request.(type) {
		case *executor.RecursiveRequest:
			request := event.Request.(*executor.RecursiveRequest)
			return NewRecursiveStrategy(request.MaxUsefulUrls), nil
		case *executor.LLMExecutorRequest:
			request := event.Request.(*executor.LLMExecutorRequest)
			return NewLLMStrategy(
				ep.llmProcessor,
				request.MaxUsefulUrls,
				request.URLSelection,
				request.Model,
			), nil
		case *executor.ExecutorRequest:
			return nil, nil
		default:
			return nil, errors.New(
				errors.ErrorTypeUnexpected,
				"Unexpected execution mode",
			)
		}
	}()
	if err != nil {
		r = executor.ExecutorResponse{
			Error: errors.New(errors.ErrorTypeUnexpected, "getting url selecction strategy", errors.WithInner(err)),
		}
		return nil
	}

	r = handlerFunc(
		ctx,
		ep,
		*event,
		robots,
		strat,
	)
	otelzap.L().Ctx(ctx).Debug("Request is handled")
	return nil
}
