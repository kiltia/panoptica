package internal

import (
	"context"

	"crawler/pkg/log"

	"go.uber.org/zap"
)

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
		log.S.Fatal("Unexpected execution mode")
		return nil
	}
}

func CrawlerResponseProcessor(
	ctx context.Context,
	stateProvider RequestStateProvider,
	eventProvider EventProvider,
	inputCh <-chan *CrawlerResponseEvent,
) {
	for {
		select {
		case <-ctx.Done():
			log.S.Debug(
				"Crawler response processor will be closed",
			)
			return
		case ev, ok := <-inputCh:
			log.S.Debug("Crawler response processor is ready for new event")
			if !ok {
				log.S.Debug(
					"Crawler response channel is closed, processor is closed",
				)
				return
			}

			err := handleCrawlerResponse(
				ctx,
				stateProvider,
				eventProvider,
				ev,
			)
			if err != nil {
				log.S.Errorw(
					"Error while handling crawler response",
					zap.Error(err),
				)
			}
		}
	}
}

func CrawlerRequestProcessor(
	ctx context.Context,
	stateProvider RequestStateProvider,
	eventProvider EventProvider,
	pubsubProvider PubSubProvider,
	storageProvider StorageProvider,
	taskExecutor TaskExecutor,
	inputCh <-chan *CrawlerRequestEvent,
) {
	for {
		select {
		case <-ctx.Done():
			log.S.Debug("Crawler request processor will be closed")
			return
		case ev, ok := <-inputCh:
			log.S.Debug("Crawler request processor recieved new event")
			if !ok {
				log.S.Debug(
					"Incoming request channel is closed, processor is closed",
				)
				return
			}
			err := handleCrawlerRequest(
				ctx,
				eventProvider,
				stateProvider,
				storageProvider,
				pubsubProvider,
				taskExecutor,
				ev,
			)
			if err != nil {
				log.S.Errorw(
					"Error while handling crawler request",
					zap.Error(err),
				)
			}
		}
	}
}

func IncomingRequestProcessor(
	ctx context.Context,
	stateProvider RequestStateProvider,
	eventProvider EventProvider,
	pubSubProvider PubSubProvider,
	storageProvider StorageProvider,
	inputCh <-chan *IncomingRequestEvent,
) {
	for {
		select {
		case <-ctx.Done():
			log.S.Debug("Crawler request processor will be closed")
			return
		case ev, ok := <-inputCh:
			if !ok {
				log.S.Debug(
					"Incoming request channel is closed, processor is closed",
				)
				return
			} else {
				log.S.Debug("Incoming request is received by processor")
			}

			handlerFunc := getHandler(ev.ExecutionMode)
			err := handleIncomingRequest(
				ctx,
				stateProvider,
				eventProvider,
				pubSubProvider,
				storageProvider,
				ev,
				handlerFunc,
			)
			if err != nil {
				log.S.Errorw(
					"Error while handling incoming request", zap.Error(err),
				)
			}
		}
	}
}
