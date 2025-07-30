package eventprocessing

import (
	"context"
	"sync"

	"crawler/internal/executor/messaging"
	"crawler/pkg/models"

	"go.uber.org/zap"
)

func (ep *EventProcessor) ScraperResponseProcessor(
	ctx context.Context,
	inputCh <-chan messaging.ScraperResponseEvent,
) {
	for {
		select {
		case <-ctx.Done():
			zap.S().Debug(
				"Scraper response processor will be closed",
			)
			return
		case ev, ok := <-inputCh:
			zap.S().Debug("Scraper response processor is ready for new event")
			if !ok {
				zap.S().Debug(
					"Scraper response channel is closed, processor is closed",
				)
				return
			}

			err := ep.handleScraperResponse(
				ctx,
				ev,
			)
			if err != nil {
				zap.S().Errorw(
					"handling crawler response",
					"error", err,
				)
			}
		}
	}
}

func (ep *EventProcessor) ScraperRequestProcessor(
	ctx context.Context,
	inputCh <-chan messaging.ScraperRequestEvent,
) {
	for {
		select {
		case <-ctx.Done():
			zap.S().Debug("Scraper request processor will be closed")
			return
		case ev, ok := <-inputCh:
			zap.S().Debug("Scraper request processor recieved new event")
			if !ok {
				zap.S().Debug(
					"Incoming request channel is closed, processor is closed",
				)
				return
			}
			err := ep.handleScraperRequest(
				ctx,
				ev,
			)
			if err != nil {
				zap.S().Errorw(
					"handling Scraper request",
					"error", err,
				)
			}
		}
	}
}

func (ep *EventProcessor) IncomingRequestProcessor(
	ctx context.Context,
	inputCh <-chan messaging.IncomingRequestEvent,
) {
	for {
		select {
		case <-ctx.Done():
			zap.S().Debug("Incoming request processor will be closed")
			return
		case ev, ok := <-inputCh:
			if !ok {
				return
			}
			baseRequest := ev.Request.GetBaseRequest()
			logger := zap.S().With(
				"request_id", ev.RequestID.String(),
				"domain", ev.Domain,
				"url", baseRequest.URL,
			)
			// NOTE(nrydanov): This is required as handling incoming request
			// is blocking, so we can reach the limit of processors
			// This shpuld be fixed using rate limiter + dynamic processor pool
			go func() {
				procCtx, cancel := context.WithCancel(ctx)
				defer cancel()
				var r models.ExecutorResponse
				defer close(ev.CallbackCh)
				defer func() {
					ev.CallbackCh <- r
				}()
				handlerFunc, err := GetHandler(baseRequest.ExecutionMode)
				if err != nil {
					logger.Fatalw(
						"getting handler",
						"error", err,
					)
					return
				}
				r = ep.handleIncomingRequest(
					procCtx,
					ev,
					logger,
					handlerFunc,
				)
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
		zap.S().Errorw("starting message relay workers", "error", err)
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
				zap.S().Debug("Incoming request worker is closed")
			}()
			ep.IncomingRequestProcessor(ctx, channels.IncomingRequests)
		}()
	}
	zap.S().Infow(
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
				zap.S().Debug("Scraper request worker is closed")
			}()
			ep.ScraperRequestProcessor(ctx, channels.ScraperRequests)
		}()
	}
	zap.S().Infow(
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
				zap.S().Debug("Scraper response worker is closed")
			}()
			ep.ScraperResponseProcessor(ctx, channels.ScraperResponses)
		}()
	}
	zap.S().Infow(
		"Started scraper response workers",
		"count", ep.config.Worker.ScraperResponseWorkers,
	)
}
