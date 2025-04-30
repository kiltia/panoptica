package internal

import (
	"context"
	"encoding/json"
	"fmt"

	"crawler/internal/executor/config"
	s "crawler/internal/executor/state"
	"crawler/pkg/dto"

	"go.uber.org/zap"
)

func singleHandler(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *IncomingRequestEvent,
	state RequestStateProvider,
	_ EventProvider,
	pubSubProvider PubSubProvider,
	storage StorageProvider,
	domain string,
) error {
	key := fmt.Sprintf(
		"%s:%s:%s",
		s.RedisPrefix,
		ev.RequestId,
		s.RedisResponsePostfix,
	)
	ctx, cancel := context.WithTimeout(ctx, config.C.Runtime.HandlerTimeout)
	defer cancel()
	defer close(ev.HttpRespCh)

	respCh := make(chan *dto.CrawlerResponse)

	err := pubSubProvider.Subscribe(logger, ctx, key, func(msg []byte) {
		m := make(map[string]any)
		err := json.Unmarshal(msg, &m)
		if err != nil {
			logger.Errorw("Error while unmarshalling message", zap.Error(err))
			return
		}

		if v, ok := m["error"]; ok {
			if v != nil {
				logger.Errorw(
					"Request finished with error",
					zap.Any("error", v),
				)
				ev.HttpRespCh <- &dto.CrawlerResponse{
					RawBody: m,
				}
				return
			}
		}

		defer close(respCh)
		// TODO(nrydanov): Handle error
		body, err := storage.GetResponse(ctx, ev.RequestId)
		if err != nil {
			logger.Errorw("Error while getting response", zap.Error(err))
			return
		}

		logger.Debug("Handler got response from storage provider")

		resp, err := parseResponse(body)
		if err != nil {
			logger.Errorw("Error while parsing response", zap.Error(err))
			return
		}

		respCh <- &resp
	})
	if err != nil {
		logger.Errorw("Error while subscribing to response", zap.Error(err))
		return err
	}

	select {
	case <-ctx.Done():
		logger.Error("Response subscription is expired, returning an error")
		ev.HttpRespCh <- nil
	case resp := <-respCh:
		logger.Debug("Handler got response from subscription")
		ev.HttpRespCh <- resp
	}

	return nil
}

// NOTE(nrydanov): This is approximate implementation and should not be used in production
func webVerificationHandler(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *IncomingRequestEvent,
	state RequestStateProvider,
	eventProvider EventProvider,
	pubSubProvider PubSubProvider,
	storage StorageProvider,
	domain string,
) error {
	key := fmt.Sprintf(
		"%s:%s:%s",
		s.RedisPrefix,
		ev.RequestId,
		s.RedisResponsePostfix,
	)
	ctx, cancel := context.WithTimeout(ctx, config.C.Runtime.HandlerTimeout)
	defer cancel()
	defer close(ev.HttpRespCh)

	respCh := make(chan *dto.CrawlerResponse)

	err := pubSubProvider.Subscribe(logger, ctx, key, func(msg []byte) {
		// TODO(nrydanov): Handle error
		defer close(respCh)

		body, err := storage.GetResponse(ctx, ev.RequestId)
		if err != nil {
			logger.Errorw("Error while getting response", zap.Error(err))
			return
		}

		resp, err := parseResponse(body)
		if err != nil {
			logger.Errorw("Error while parsing response", zap.Error(err))
			return
		}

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
				logger.Errorw(
					"Error while saving request body", zap.Error(err),
				)
			}
			err = eventProvider.FireCrawlerRequest(logger, &CrawlerRequestEvent{
				RequestId: ev.RequestId,
				Domain:    domain,
			})
			if err != nil {
				logger.Errorw(
					"Error while firing crawler request", zap.Error(err),
				)
			}
		}

		respCh <- &resp
	})
	if err != nil {
		return err
	}

	for cr := range respCh {
		ev.HttpRespCh <- cr
	}
	return nil
}

type ExecutionMode string

// enum strategy
const (
	StrategySingle ExecutionMode = "single"
	StrategyWV     ExecutionMode = "wv"
)
