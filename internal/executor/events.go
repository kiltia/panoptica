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
	domain string,
)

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
				"Content is done, Crawler response processor will be closed",
			)
			return
		default:
			ev, ok := <-inputCh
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
				log.S.Error(
					"Error while handling crawler response",
				)
			}
			// TODO(nrydanov): Add active domains crawling logic
			// default:
		}
	}
}

func CrawlerRequestProcessor(
	ctx context.Context,
	stateProvider RequestStateProvider,
	eventProvider EventProvider,
	pubsubProvider PubSubProvider,
	taskExecutor TaskExecutor,
	inputCh <-chan *CrawlerRequestEvent,
) {
	for {
		select {
		case <-ctx.Done():
			log.S.Debug("Content is done, request processor will be closed")
			return
		default:
			ev, ok := <-inputCh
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
				pubsubProvider,
				taskExecutor,
				ev,
			)
			if err != nil {
				log.S.Error(
					"Error while handling crawler request",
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
	inputCh <-chan *IncomingRequestEvent,
) {
	for {
		select {
		case <-ctx.Done():
			log.S.Debug("Content is done, request processor will be closed")
			return
		default:
			log.S.Debug("Incoming request processor is ready for new event")
			ev, ok := <-inputCh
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
				ev,
				handlerFunc,
			)
			if err != nil {
				log.S.Error(
					"Error while handling incoming request",
				)
			}
		}
	}
}
