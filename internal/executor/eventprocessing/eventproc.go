package eventprocessing

import (
	"context"
	"sync"

	"crawler/internal/executor/messaging"
	"crawler/pkg/log"
	"crawler/pkg/models"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func (ep *EventProcessor) ScraperResponseProcessor(
	ctx context.Context,
	inputCh <-chan messaging.ScraperResponseEvent,
) {
	tracer := otel.Tracer("executor.eventprocessing")

	for {
		select {
		case <-ctx.Done():
			log.S(ctx).Debug(
				"Scraper response processor will be closed",
			)
			return
		case ev, ok := <-inputCh:
			if !ok {
				log.S(ctx).Debug(
					"Scraper response channel is closed, processor is closed",
				)
				return
			}

			ctx, span := tracer.Start(
				ctx,
				"ScraperResponseProcessor.handleEvent",
				trace.WithAttributes(
					attribute.String("request_id", ev.RequestID.String()),
					attribute.String("domain", ev.Domain),
				),
			)

			log.S(ctx).
				Debug("Scraper response processor is ready for new event")

			err := ep.handleScraperResponse(
				ctx,
				ev,
			)
			if err != nil {
				span.RecordError(err)
				log.S(ctx).Errorw(
					"handling crawler response",
					"error", err,
				)
			}
			span.End()
		}
	}
}

func (ep *EventProcessor) ScraperRequestProcessor(
	ctx context.Context,
	inputCh <-chan messaging.ScraperRequestEvent,
) {
	tracer := otel.Tracer("executor.eventprocessing")

	for {
		select {
		case <-ctx.Done():
			log.S(ctx).Debug("Scraper request processor will be closed")
			return
		case ev, ok := <-inputCh:
			if !ok {
				log.S(ctx).Debug(
					"Incoming request channel is closed, processor is closed",
				)
				return
			}

			ctx, span := tracer.Start(
				ctx,
				"ScraperRequestProcessor.handleEvent",
				trace.WithAttributes(
					attribute.String("request_id", ev.RequestID.String()),
					attribute.String("domain", ev.Domain),
				),
			)

			log.S(ctx).Debug("Scraper request processor recieved new event")

			err := ep.handleScraperRequest(
				ctx,
				ev,
			)
			if err != nil {
				span.RecordError(err)
				log.S(ctx).Errorw(
					"handling Scraper request",
					"error", err,
				)
			}
			span.End()
		}
	}
}

func (ep *EventProcessor) IncomingRequestProcessor(
	ctx context.Context,
	inputCh <-chan messaging.IncomingRequestEvent,
) {
	tracer := otel.Tracer("executor.eventprocessing")

	for {
		select {
		case <-ctx.Done():
			log.S(ctx).Debug("Incoming request processor will be closed")
			return
		case ev, ok := <-inputCh:
			if !ok {
				return
			}
			baseRequest := ev.Request.GetBaseRequest()
			// NOTE(nrydanov): This is required as handling incoming request
			// is blocking, so we can reach the limit of processors
			// This shpuld be fixed using rate limiter + dynamic processor pool
			go func() {
				procCtx, span := tracer.Start(
					ctx,
					"IncomingRequestProcessor.handleEvent",
					trace.WithAttributes(
						attribute.String("request_id", ev.RequestID.String()),
						attribute.String("url", baseRequest.URL),
						attribute.String(
							"execution_mode",
							string(baseRequest.ExecutionMode),
						),
						attribute.String("domain", ev.Domain),
					),
				)
				defer span.End()

				procCtx, cancel := context.WithCancel(procCtx)
				defer cancel()
				var r models.ExecutorResponse
				defer close(ev.CallbackCh)
				defer func() {
					ev.CallbackCh <- r
				}()
				handlerFunc, err := GetHandler(baseRequest.ExecutionMode)
				if err != nil {
					span.RecordError(err)
					log.S(procCtx).With(
						"request_id", ev.RequestID.String(),
						"url", baseRequest.URL,
					).Fatalw(
						"getting handler",
						"error", err,
					)
					return
				}
				// Create a logger with request context for the handler
				contextLogger := log.S(procCtx).With(
					"request_id", ev.RequestID.String(),
					"url", baseRequest.URL,
				).Desugar().Sugar()
				r = ep.handleIncomingRequest(
					procCtx,
					ev,
					contextLogger,
					handlerFunc,
				)
				if r.Error != nil {
					span.RecordError(r.Error)
				}
			}()
		}
	}
}

func (ep *EventProcessor) StartWorkers(
	ctx context.Context,
	channels ChannelState,
	wg *sync.WaitGroup,
) {
	ep.startMessageRelayWorkers(ctx, channels, wg)
	ep.startChannelWorkers(ctx, channels, wg)
}

// startMessageRelayWorkers starts message relay workers that forward messages to Go channels
func (ep *EventProcessor) startMessageRelayWorkers(
	ctx context.Context,
	channels ChannelState,
	wg *sync.WaitGroup,
) {
	if err := ep.eventProvider.StartMessageRelay(ctx, &channels, wg); err != nil {
		log.S(ctx).Errorw("starting message relay workers", "error", err)
	}
}

// startChannelWorkers starts workers for processing events from channels
func (ep *EventProcessor) startChannelWorkers(
	ctx context.Context,
	channels ChannelState,
	wg *sync.WaitGroup,
) {
	ep.startIncomingRequestWorkers(ctx, channels, wg)
	ep.startScraperRequestWorkers(ctx, channels, wg)
	ep.startScraperResponseWorkers(ctx, channels, wg)
}

// startIncomingRequestWorkers starts workers for incoming request processing
func (ep *EventProcessor) startIncomingRequestWorkers(
	ctx context.Context,
	channels ChannelState,
	wg *sync.WaitGroup,
) {
	wg.Add(ep.config.Worker.IncomingRequestWorkers)
	for range ep.config.Worker.IncomingRequestWorkers {
		go func() {
			defer func() {
				wg.Done()
				log.S(ctx).Debug("Incoming request worker is closed")
			}()
			ep.IncomingRequestProcessor(ctx, channels.IncomingRequests)
		}()
	}
	log.S(ctx).Infow(
		"Started incoming request workers",
		"count", ep.config.Worker.IncomingRequestWorkers,
	)
}

// startScraperRequestWorkers starts workers for scraper request processing
func (ep *EventProcessor) startScraperRequestWorkers(
	ctx context.Context,
	channels ChannelState,
	wg *sync.WaitGroup,
) {
	wg.Add(ep.config.Worker.MaxParallelRequests)
	for range ep.config.Worker.MaxParallelRequests {
		go func() {
			defer func() {
				wg.Done()
				log.S(ctx).Debug("Scraper request worker is closed")
			}()
			ep.ScraperRequestProcessor(ctx, channels.ScraperRequests)
		}()
	}
	log.S(ctx).Infow(
		"Started scraper request workers",
		"count", ep.config.Worker.MaxParallelRequests,
	)
}

// startScraperResponseWorkers starts workers for scraper response processing
func (ep *EventProcessor) startScraperResponseWorkers(
	ctx context.Context,
	channels ChannelState,
	wg *sync.WaitGroup,
) {
	wg.Add(ep.config.Worker.ScraperResponseWorkers)
	for range ep.config.Worker.ScraperResponseWorkers {
		go func() {
			defer func() {
				wg.Done()
				log.S(ctx).Debug("Scraper response worker is closed")
			}()
			ep.ScraperResponseProcessor(ctx, channels.ScraperResponses)
		}()
	}
	log.S(ctx).Infow(
		"Started scraper response workers",
		"count", ep.config.Worker.ScraperResponseWorkers,
	)
}
