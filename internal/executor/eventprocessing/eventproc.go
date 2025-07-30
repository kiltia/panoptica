package eventprocessing

import (
	"context"
	"sync"

	"crawler/internal/executor/config"
	"crawler/internal/executor/eventprovider"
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
	cfg := ep.config.Worker

	if cfg.EventProvider == config.EventProviderKafka {
		wg.Add(cfg.KafkaConsumerWorkers)
		for range cfg.KafkaConsumerWorkers {
			go func() {
				defer func() {
					wg.Done()
					zap.S().Debug("Kafka consumer is closed")
				}()
				KafkaReader(
					ctx,
					&channels,
					ep.eventProvider.(eventprovider.KafkaEventProvider).GetConsumer(),
				)
			}()
		}
	}

	{
		incomingRequestsProcessor := func() {
			zap.S().Debug("Starting incoming request processor")
			defer func() {
				wg.Done()
				zap.S().Debug("Incoming request processor is closed")
			}()
			ep.IncomingRequestProcessor(
				ctx,
				channels.IncomingRequests,
			)
		}

		wg.Add(cfg.IncomingRequestWorkers)
		for range cfg.IncomingRequestWorkers {
			go incomingRequestsProcessor()
		}

		scraperRequestsProcessor := func() {
			zap.S().Debug("Starting incoming request processor")
			defer func() {
				wg.Done()
				zap.S().Debug("Scraper request processor is closed")
			}()
			ep.ScraperRequestProcessor(
				ctx,
				channels.ScraperRequests,
			)
		}

		wg.Add(cfg.MaxParallelRequests)
		for range cfg.MaxParallelRequests {
			go scraperRequestsProcessor()
		}

		scraperResponseProcessor := func() {
			zap.S().Debug("Starting incoming request processor")
			defer func() {
				wg.Done()
				zap.S().Debug("Scraper response processor is closed")
			}()
			ep.ScraperResponseProcessor(
				ctx,
				channels.ScraperResponses,
			)
		}

		wg.Add(cfg.ScraperResponseWorkers)
		for range cfg.ScraperResponseWorkers {
			go scraperResponseProcessor()
		}
	}
}
