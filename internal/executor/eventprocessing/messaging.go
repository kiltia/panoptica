package eventprocessing

import (
	"context"

	"github.com/goccy/go-json"

	"crawler/internal/executor/messaging"
	"crawler/pkg/errors"
	"crawler/pkg/models"
	"crawler/pkg/urls"
	"crawler/pkg/util/channels"

	"github.com/google/uuid"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.uber.org/zap"
)

type ChannelState struct {
	IncomingRequests chan messaging.IncomingRequestEvent
	ScraperRequests  chan messaging.ScraperRequestEvent
	ScraperResponses chan messaging.ScraperResponseEvent
}

// scheduleScraperRequest manages domain-level concurrency control and schedules scraper requests.
// It implements the following logic:
// 1. If domainLock is enabled, tries to acquire an exclusive lock for the domain
// 2. If lock is acquired (or domainLock is disabled), immediately sends the request to scraper
// 3. If domain is already locked by another request, adds this request to pending queue
// 4. Pending requests will be processed when the domain lock is released
func (ep *EventProcessor) scheduleScraperRequest(
	ctx context.Context,
	requestEvent messaging.ScraperRequestEvent,
	domainLock bool,
) error {
	tracer := otel.Tracer("executor.handlers")
	ctx, span := tracer.Start(ctx, "scheduleScraperRequest")
	defer span.End()

	otelzap.Ctx(ctx).Debug("Scheduling scraper request")
	locked, err := ep.state.TryLockDomain(
		ctx,
		requestEvent.Domain,
		requestEvent.RequestID,
	)
	if err != nil {
		span.RecordError(err)
		return errors.New(
			errors.ErrorTypeComponent,
			"locking domain",
			errors.WithInner(err),
			errors.WithErrorCode(errors.ErrorCodeStateProviderError),
		)
	}
	if locked || !domainLock {
		if err := ep.eventProvider.Fire(logger, requestEvent); err != nil {
			return errors.New(
				errors.ErrorTypeComponent,
				"firing crawler request",
				errors.WithErrorCode(errors.ErrorCodeEventProviderError),
				errors.WithInner(err),
			)
		}
	} else {
		if err := ep.state.AddPendingRequests(ctx, []uuid.UUID{requestEvent.RequestID}, requestEvent.Domain); err != nil {
			return errors.New(
				errors.ErrorTypeComponent,
				"adding pending request",
				errors.WithErrorCode(errors.ErrorCodeStateProviderError),
				errors.WithInner(err),
			)
		}
	}

	return nil
}

// createResponseStream converts a list of URLs into individual executor requests and processes them concurrently.
// It performs the following operations:
// 1. Converts MapReduceRequest into individual ExecutorRequest for each URL
// 2. Saves each request to state storage with unique UUID
// 3. Creates response channels and fires IncomingRequestEvent for each URL
// 4. Returns a fan-in channel that streams all responses
func (ep *EventProcessor) createResponseStream(
	ctx context.Context,
	urls []urls.ScrapedURL,
	r models.MapReduceRequest,
	domain string,
) (<-chan models.ExecutorResponse, error) {
	chs := make([]chan models.ExecutorResponse, len(urls))
	for i := range chs {
		chs[i] = make(chan models.ExecutorResponse)
	}

	for i, url := range urls {
		newRequest := r.ConvertToSingleRequest()
		newRequest.URL = url.ResolvedURL
		newUUID := uuid.New()
		// TODO(nrydanov): Do there smth better
		serializedBody, err := json.Marshal(newRequest)
		if err != nil {
			return nil, err
		}
		if err = ep.state.SaveRequestBody(
			ctx,
			newUUID,
			serializedBody,
			domain,
		); err != nil {
			return nil, errors.New(
				errors.ErrorTypeComponent,
				"saving request body",
				errors.WithInner(err),
				errors.WithErrorCode(errors.ErrorCodeStateProviderError),
			)
		}

		if err := ep.eventProvider.Fire(zap.S(),
			messaging.IncomingRequestEvent{
				RequestID:  newUUID,
				Request:    &newRequest,
				CallbackCh: chs[i],
			}); err != nil {
			return nil, errors.New(
				errors.ErrorTypeComponent,
				"firing crawler request",
				errors.WithInner(err),
			)
		}
	}

	return channels.FanIn(ctx, channels.ConvertReadOnly(chs)...), nil
}
