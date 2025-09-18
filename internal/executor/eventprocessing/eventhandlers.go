package eventprocessing

import (
	"context"
	"encoding/json"
	"fmt"

	"crawler/internal/executor/messaging"
	"crawler/internal/executor/state"
	"crawler/pkg/errors"
	"crawler/pkg/executor"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"

	"github.com/google/uuid"
	"github.com/temoto/robotstxt"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"resty.dev/v3"
)

func (ep *EventProcessor) handlePubsubMessage(
	ctx context.Context,
	msg []byte,
	requestID uuid.UUID,
) (*scraper.ScrapeResponse, error) {
	resp := scraper.ScrapeResponse{}
	otelzap.S().
		Ctx(ctx).
		Debugw("Got message from pubsub", "message", string(msg))

	if err := json.Unmarshal(msg, &resp); err != nil {
		return nil, errors.New(
			errors.ErrorTypeUnexpected,
			"unmarshalling message",
			errors.WithInner(err),
		)
	}

	if resp.Error != nil {
		return &resp, fmt.Errorf("error in pubsub message: %w", resp.Error)
	}

	body, err := ep.storage.GetResponse(ctx, requestID)
	otelzap.S().
		Ctx(ctx).
		Debugw("Got response from storage provider", "body_size", len(body))
	if err != nil {
		return nil, errors.New(
			errors.ErrorTypeComponent,
			"getting response",
			errors.WithErrorCode(errors.ErrorCodeStorageError),
		)
	}
	otelzap.Ctx(ctx).Debug("Handler got response from storage provider")

	return scraper.ParseResponse(body)
}

func (ep *EventProcessor) handleScraperResponse(
	ctx context.Context,
	event messaging.ScraperResponseEvent,
) error {
	otelzap.Ctx(ctx).Debug("Handling crawler response")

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
		otelzap.Ctx(ctx).Debug("Extracted next request ID")
		if err := ep.eventProvider.Fire(ctx,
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
	otelzap.Ctx(ctx).Debug("Handling crawler request")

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
			otelzap.S().Ctx(ctx).Errorw("notifying pubsub", "error", err)
		} else {
			otelzap.Ctx(ctx).Debug("Sent notification for incoming request handler")
		}
	}()

	var body scraper.ScrapeRequest

	rawBody, err := ep.state.GetRequestBody(ctx, event.RequestID)
	if err != nil {
		err = errors.New(
			errors.ErrorTypeComponent,
			"getting request body from state",
			errors.WithInner(err),
		)
		return err
	} else {
		otelzap.S().Ctx(ctx).Debugw(
			"Request body is retrieved",
			"body_size", len(rawBody),
		)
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

		return ep.taskExecutor.PerformRequest(
			ep.state,
			ctx,
			event,
			body,
		)
	}()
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
		otelzap.S().Ctx(ctx).Debugw("Response is saved")
	}

	if err = ep.eventProvider.Fire(
		ctx,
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
	handlerFunc ExecutionHandler,
) executor.ExecutorResponse {
	tracer := otel.Tracer("executor.eventprocessing")
	ctx, span := tracer.Start(ctx, "EventProcessor.handleIncomingRequest",
		trace.WithAttributes(
			attribute.String("request_id", event.RequestID.String()),
			attribute.String("domain", event.Domain),
		),
	)
	defer span.End()

	var err error
	otelzap.Ctx(ctx).Debug("Handling incoming request")

	baseRequest := event.Request.GetBaseRequest()
	baseRequest.ParsedURL, err = urls.ParseRawURL(baseRequest.URL)
	if err != nil {
		return executor.ExecutorResponse{Error: err}
	}

	event.Domain = urls.ExtractDomain(*baseRequest.ParsedURL)

	serialized, err := json.Marshal(event.Request)
	if err != nil {
		return executor.ExecutorResponse{Error: err}
	}

	if err := ep.state.SaveRequestBody(
		ctx, event.RequestID, serialized, event.Domain,
	); err != nil {
		return executor.ExecutorResponse{Error: err}
	} else {
		otelzap.S().Ctx(ctx).Debugw("Request body is saved", "body_size", len(serialized))
	}

	robots := fetchRobotsTxt(ep.httpClient, ctx, event.Request)

	return handlerFunc(
		ep,
		ctx,
		ep.config,
		event,
		robots,
	)
}

// Deprecated: RobotsTxtChecker from pkg/robots/checker.go should be used instead
func fetchRobotsTxt(
	httpClient *resty.Client,
	ctx context.Context,
	request executor.Request,
) *robotstxt.RobotsData {
	if request.ShouldSkipRobotsCheck() {
		return &robotstxt.RobotsData{}
	}

	var resp []byte
	var status int
	var err error

	// Try https first, then http as fallback
	for _, robotsURL := range request.GetRobotsTxtURLs() {
		r, reqErr := httpClient.R().Get(robotsURL)
		if reqErr != nil {
			continue
		}
		resp = r.Bytes()
		status = r.StatusCode()
		err = nil
		break
	}

	if err != nil {
		otelzap.S().Ctx(ctx).Debugw("getting robots.txt", "error", err)
		return &robotstxt.RobotsData{}
	}

	robots, err := robotstxt.FromStatusAndBytes(status, resp)
	if err != nil {
		otelzap.S().Ctx(ctx).Debugw("parsing robots.txt", "error", err)
		return &robotstxt.RobotsData{}
	}

	return robots
}
