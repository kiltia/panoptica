package internal

import (
	"context"
	"sync"

	"crawler/internal/executor/config"
	"crawler/pkg/dto"

	"go.uber.org/zap"
	"resty.dev/v3"
)

type EventProcessor struct {
	state         RequestStateProvider
	pubsub        PubSubProvider
	storage       StorageProvider
	eventProvider EventProvider
	taskExecutor  TaskExecutor
	httpClient    *resty.Client
}

func NewEventProcessor(
	stateProvider RequestStateProvider,
	eventProvider EventProvider,
	pubsubProvider PubSubProvider,
	storageProvider StorageProvider,
	taskExecutor TaskExecutor,
	httpClient *resty.Client,
) *EventProcessor {
	return &EventProcessor{
		state:         stateProvider,
		eventProvider: eventProvider,
		pubsub:        pubsubProvider,
		storage:       storageProvider,
		taskExecutor:  taskExecutor,
		httpClient:    httpClient,
	}
}

type ExecutionHandler func(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *IncomingRequestEvent,
) error

func (eh *EventProcessor) GetHandler(mode dto.ExecutionMode) ExecutionHandler {
	switch mode {
	case dto.StrategySingle:
		return eh.singleHandler
	case dto.StrategyWV:
		return eh.webVerificationHandler
	default:
		zap.S().Warnw("Unexpected execution mode", "mode", mode)
		return nil
	}
}

func (eh *EventProcessor) ScraperResponseProcessor(
	ctx context.Context,
	inputCh <-chan *ScraperResponseEvent,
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

func (eh *EventProcessor) CrawlerRequestProcessor(
	ctx context.Context,
	inputCh <-chan *ScraperRequestEvent,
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
	inputCh <-chan *IncomingRequestEvent,
) {
	for {
		select {
		case <-ctx.Done():
			zap.S().Debug("Crawler request processor will be closed")
			return
		case ev, ok := <-inputCh:
			if !ok {
				zap.S().Debug(
					"Incoming request channel is closed, processor is closed",
				)
				return
			} else {
				zap.S().Debug("Incoming request is received by processor")
			}

			handlerFunc := eh.GetHandler(ev.Request.ExecutionMode)
			err := eh.handleIncomingRequest(
				ctx,
				ev,
				handlerFunc,
			)
			if err != nil {
				zap.S().Errorw(
					"Error while handling incoming request",
					"error", err,
				)
				ev.ErrCh <- err
			}
		}
	}
}

func (eh *EventProcessor) StartWorkers(
	ctx context.Context,
	appState *AppState,
	wg *sync.WaitGroup,
) {
	cfg := appState.Config

	eventHandler := appState.EventProcessor

	if cfg.Runtime.EventProvider == config.EventProviderKafka {
		wg.Add(cfg.Runtime.KafkaConsumerWorkers)
		for range cfg.Runtime.KafkaConsumerWorkers {
			go func() {
				defer func() {
					wg.Done()
					zap.S().Debug("Kafka consumer is closed")
				}()
				KafkaReader(
					ctx,
					&appState.Channels,
					eh.eventProvider.(KafkaEventProvider).Consumer,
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
			eventHandler.IncomingRequestProcessor(
				ctx,
				appState.Channels.IncomingRequests,
			)
		}

		wg.Add(cfg.Runtime.IncomingRequestWorkers)
		for range cfg.Runtime.IncomingRequestWorkers {
			go incomingRequestsProcessor()
		}

		crawlerRequestsProcessor := func() {
			defer func() {
				wg.Done()
				zap.S().Debug("Crawler request processor is closed")
			}()
			eventHandler.CrawlerRequestProcessor(
				ctx,
				appState.Channels.CrawlerRequests,
			)
		}

		wg.Add(cfg.Runtime.MaxParallelRequests)
		for range cfg.Runtime.MaxParallelRequests {
			go crawlerRequestsProcessor()
		}

		crawlerResponseProcessor := func() {
			defer func() {
				wg.Done()
				zap.S().Debug("Crawler response processor is closed")
			}()
			eventHandler.ScraperResponseProcessor(
				ctx,
				appState.Channels.ScraperResponses,
			)
		}

		wg.Add(cfg.Runtime.ScraperResponseWorkers)
		for range cfg.Runtime.ScraperResponseWorkers {
			go crawlerResponseProcessor()
		}
	}
}
