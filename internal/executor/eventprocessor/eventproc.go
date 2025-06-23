package eventprocessor

import (
	"context"
	"sync"

	"crawler/internal/executor/config"
	ep "crawler/internal/executor/eventprovider"
	"crawler/internal/executor/messaging"
	"crawler/pkg/dto"
	"crawler/pkg/errors"

	"go.uber.org/zap"
)

func (eh *EventProcessor) ScraperResponseProcessor(
	ctx context.Context,
	inputCh <-chan *messaging.ScraperResponseEvent,
) {
	for {
		select {
		case <-ctx.Done():
			zap.S().Debug(
				"Crawler response processor will be closed",
			)
			return
		case ev, ok := <-inputCh:
			zap.S().Debug("Crawler response processor is ready for new event")
			if !ok {
				zap.S().Debug(
					"Crawler response channel is closed, processor is closed",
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
	inputCh <-chan *messaging.ScraperRequestEvent,
) {
	for {
		select {
		case <-ctx.Done():
			zap.S().Debug("Crawler request processor will be closed")
			return
		case ev, ok := <-inputCh:
			zap.S().Debug("Crawler request processor recieved new event")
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
					"Error while handling crawler request",
					"error", err,
				)
			}
		}
	}
}

func (eh *EventProcessor) IncomingRequestProcessor(
	ctx context.Context,
	inputCh <-chan *messaging.IncomingRequestEvent,
) {
	for {
		select {
		case <-ctx.Done():
			zap.S().Debug("Crawler request processor will be closed")
			return
		case ev, ok := <-inputCh:
			logger := zap.S().With(
				"request_id", ev.RequestId.String(),
				"domain", ev.Domain,
				"event", ev,
			)
			if !ok {
				return
			}
			go func() {
				defer close(ev.CallbackCh)
				handlerFunc, err := eh.GetHandler(ev.Request.ExecutionMode)
				if err != nil {
					logger.Errorw(
						"Error while getting handler",
						"error", err,
					)
					return
				}
				r, err := eh.handleIncomingRequest(
					ctx,
					ev,
					logger,
					handlerFunc,
				)
				if err != nil {
					zap.S().Errorw(
						"Error while handling incoming request",
						"error", err,
					)
					ev.CallbackCh <- &dto.ExecutorResponse{
						Error: errors.NewUnexpectedError(err.Error(), nil, err),
					}
				} else {
					ev.CallbackCh <- r
				}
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
				zap.S().Debug("Crawler request processor is closed")
			}()
			eh.ScraperRequestProcessor(
				ctx,
				channels.CrawlerRequests,
			)
		}

		wg.Add(cfg.MaxParallelRequests)
		for range cfg.MaxParallelRequests {
			go scraperRequestsProcessor()
		}

		scraperResponseProcessor := func() {
			defer func() {
				wg.Done()
				zap.S().Debug("Crawler response processor is closed")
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
