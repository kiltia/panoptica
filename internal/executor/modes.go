package internal

import (
	"context"
	"encoding/json"
	"fmt"

	"crawler/internal/executor/config"
	s "crawler/internal/executor/state"
	"crawler/pkg/parse"

	"go.uber.org/zap"
)

func singleHandler(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *IncomingRequestEvent,
	state RequestStateProvider,
	_ EventProvider,
	pubSubProvider PubSubProvider,
	domain string,
) {
	key := fmt.Sprintf(
		"%s:%s:%s",
		s.RedisPrefix,
		ev.RequestId,
		s.RedisResponsePostfix,
	)
	ctx, cancel := context.WithTimeout(ctx, config.C.Runtime.HandlerTimeout)
	defer cancel()
	defer close(ev.HttpRespCh)

	respCh := make(chan *parse.CrawlerResponse)

	pubSubProvider.Subscribe(logger, ctx, key, func(msg []byte) {
		// TODO(nrydanov): Handle error
		resp, _ := parseResponse(msg)

		respCh <- &resp
		close(respCh)
	})

	resp := <-respCh
	logger.Debug("Handler got response from subscription")
	ev.HttpRespCh <- resp
}

func webVerificationHandler(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *IncomingRequestEvent,
	state RequestStateProvider,
	eventProvider EventProvider,
	pubSubProvider PubSubProvider,
	domain string,
) {
	key := fmt.Sprintf(
		"%s:%s:%s",
		s.RedisPrefix,
		ev.RequestId,
		s.RedisResponsePostfix,
	)
	ctx, cancel := context.WithTimeout(ctx, config.C.Runtime.HandlerTimeout)
	defer cancel()
	defer close(ev.HttpRespCh)

	respCh := make(chan *parse.CrawlerResponse)

	pubSubProvider.Subscribe(logger, ctx, key, func(msg []byte) {
		// TODO(nrydanov): Handle error
		defer close(respCh)
		resp, _ := parseResponse(msg)

		urls := resp.PartialBody.GetCrawledUrls()

		request := ev.Request

		for _, url := range urls {
			request.Url = url
			// TODO(nrydanov): Do there smth better
			serializedBody, _ := json.Marshal(request)
			err := state.SaveRequestBody(
				ctx,
				ev.RequestId,
				serializedBody,
				domain,
			)
			if err != nil {
				logger.Error(
					"Error while saving request body",
				)
			}
			err = eventProvider.FireCrawlerRequest(logger, &CrawlerRequestEvent{
				RequestId: ev.RequestId,
				Domain:    domain,
			})
			if err != nil {
				logger.Error(
					"Error while firing crawler request",
				)
			}
		}

		respCh <- &resp
	})

	for cr := range respCh {
		ev.HttpRespCh <- cr
	}
}

type ExecutionMode string

// enum strategy
const (
	StrategySingle ExecutionMode = "single"
	StrategyWV     ExecutionMode = "wv"
)
