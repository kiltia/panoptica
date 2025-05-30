package internal

import (
	"context"
	"sync"

	"crawler/internal/executor/config"

	"go.uber.org/zap"
)

type EventProcessor struct {
	state         RequestStateProvider
	pubsub        PubSubProvider
	storage       StorageProvider
	eventProvider EventProvider
	taskExecutor  TaskExecutor
}

func NewEventHandler(
	stateProvider RequestStateProvider,
	eventProvider EventProvider,
	pubsubProvider PubSubProvider,
	storageProvider StorageProvider,
	taskExecutor TaskExecutor,
) *EventProcessor {
	return &EventProcessor{
		state:         stateProvider,
		eventProvider: eventProvider,
		pubsub:        pubsubProvider,
		storage:       storageProvider,
		taskExecutor:  taskExecutor,
	}
}

type ExecutionHandler func(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *IncomingRequestEvent,
	state RequestStateProvider,
	eventProvider EventProvider,
	pubSubProvider PubSubProvider,
	storage StorageProvider,
	domain string,
) error

func getHandler(mode ExecutionMode) ExecutionHandler {
	switch mode {
	case StrategySingle:
		return singleHandler
	case StrategyWV:
		return webVerificationHandler
	default:
		zap.S().Fatal("Unexpected execution mode")
		return nil
	}
}

func (eh *EventProcessor) CrawlerResponseProcessor(
	ctx context.Context,
	inputCh <-chan *CrawlerResponseEvent,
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

			err := eh.handleCrawlerResponse(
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
	inputCh <-chan *CrawlerRequestEvent,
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
			err := eh.handleCrawlerRequest(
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

			handlerFunc := getHandler(ev.ExecutionMode)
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
			eventHandler.CrawlerResponseProcessor(
				ctx,
				appState.Channels.CrawlerResponses,
			)
		}

		wg.Add(cfg.Runtime.CrawlerResponseWorkers)
		for range cfg.Runtime.CrawlerResponseWorkers {
			go crawlerResponseProcessor()
		}
	}
}
