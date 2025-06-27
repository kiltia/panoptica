package eventprocessor

import (
	"context"
	"sync"

	"crawler/internal/executor/config"
	ep "crawler/internal/executor/eventprovider"
	"crawler/internal/executor/messaging"
	"crawler/pkg/dto"

	"go.uber.org/zap"
)

func (eh *EventProcessor) ScraperResponseProcessor(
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

			err := eh.handleScraperResponse(
				ctx,
				ev,
			)
			if err != nil {
				zap.S().Errorw(
					"Error while handling crawler response",
					"error", err,
				)
			}
		}
	}
}

func (eh *EventProcessor) ScraperRequestProcessor(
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
			err := eh.handleScraperRequest(
				ctx,
				ev,
			)
			if err != nil {
				zap.S().Errorw(
					"Error while handling Scraper request",
					"error", err,
				)
			}
		}
	}
}

func (eh *EventProcessor) IncomingRequestProcessor(
	ctx context.Context,
	inputCh <-chan messaging.IncomingRequestEvent,
) {
	for {
		select {
		case <-ctx.Done():
			zap.S().Debug("Incoming request processor will be closed")
			return
		case ev, ok := <-inputCh:
			logger := zap.S().With(
				"request_id", ev.RequestId.String(),
				"domain", ev.Domain,
				"url", ev.Request.Url,
			)
			if !ok {
				return
			}
			go func() {
				var r dto.ExecutorResponse
				defer close(ev.CallbackCh)
				defer func() {
					ev.CallbackCh <- r
				}()
				handlerFunc, err := eh.GetHandler(ev.Request.ExecutionMode)
				if err != nil {
					logger.Errorw(
						"Error while getting handler",
						"error", err,
					)
					return
				}
				r = eh.handleIncomingRequest(
					ctx,
					ev,
					logger,
					handlerFunc,
				)
			}()
		}
	}
}

func (eh *EventProcessor) StartWorkers(
	ctx context.Context,
	channels ChannelState,
	wg *sync.WaitGroup,
) {
	cfg := eh.runtimeConfig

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
					eh.eventProvider.(ep.KafkaEventProvider).Consumer,
				)
			}()
		}
	}

	{
		incomingRequestsProcessor := func() {
			defer func() {
				wg.Done()
				zap.S().Debug("Incoming request processor is closed")
			}()
			eh.IncomingRequestProcessor(
				ctx,
				channels.IncomingRequests,
			)
		}

		wg.Add(cfg.IncomingRequestWorkers)
		for range cfg.IncomingRequestWorkers {
			go incomingRequestsProcessor()
		}

		scraperRequestsProcessor := func() {
			defer func() {
				wg.Done()
				zap.S().Debug("Scraper request processor is closed")
			}()
			eh.ScraperRequestProcessor(
				ctx,
				channels.ScraperRequests,
			)
		}

		wg.Add(cfg.MaxParallelRequests)
		for range cfg.MaxParallelRequests {
			go scraperRequestsProcessor()
		}

		scraperResponseProcessor := func() {
			defer func() {
				wg.Done()
				zap.S().Debug("Scraper response processor is closed")
			}()
			eh.ScraperResponseProcessor(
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
