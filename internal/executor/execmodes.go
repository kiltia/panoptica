package internal

import (
	"context"
	"encoding/json"
	"fmt"

	"crawler/internal/executor/config"
	s "crawler/internal/executor/state"
	"crawler/pkg/dto"
	"crawler/pkg/util/channels"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (eh *EventProcessor) singleHandler(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *IncomingRequestEvent,
	domain string,
) error {
	key := fmt.Sprintf(
		"%s:%s:%s",
		s.RedisPrefix,
		ev.RequestId,
		s.RedisResponsePostfix,
	)

	respCh := make(chan *dto.ScraperResponse)

	err := eh.pubsub.Subscribe(logger, ctx, key, func(msg []byte) {
		defer close(respCh)
		m := make(map[string]any)
		err := json.Unmarshal(msg, &m)
		if err != nil {
			logger.Errorw("Error while unmarshalling message", "error", err)
			return
		}

		if v, ok := m["error"]; ok {
			if v != nil {
				logger.Errorw(
					"Request finished with error",
					zap.Any("error", v),
				)
				ev.RespCh <- &dto.ScraperResponse{
					RawBody: m,
				}
				return
			}
		}

		// TODO(nrydanov): Handle error
		body, err := eh.storage.GetResponse(ctx, ev.RequestId)
		if err != nil {
			logger.Errorw("Error while getting response", "error", err)
			return
		}

		logger.Debug("Handler got response from storage provider")

		resp, err := parseResponse(body)
		if err != nil {
			logger.Errorw("Error while parsing response", "error", err)
			return
		}

		respCh <- &resp
	})
	if err != nil {
		logger.Errorw("Error while subscribing to response", "error", err)
		return err
	}

	select {
	case <-ctx.Done():
		logger.Error("Response subscription is expired, returning an error")
		ev.RespCh <- nil
	case resp := <-respCh:
		logger.Debug("Handler got response from subscription")
		ev.RespCh <- resp
	}

	return nil
}

// NOTE(nrydanov): This is approximate implementation and should not be used in production
func (eh *EventProcessor) webVerificationHandler(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *IncomingRequestEvent,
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

	respCh := make(chan *dto.ScraperResponse)

	err := eh.pubsub.Subscribe(logger, ctx, key, func(msg []byte) {
		// TODO(nrydanov): Handle error
		defer close(respCh)

		body, err := eh.storage.GetResponse(ctx, ev.RequestId)
		if err != nil {
			logger.Errorw("Error while getting response", "error", err)
			return
		}

		resp, err := parseResponse(body)
		if err != nil {
			logger.Errorw("Error while parsing response", "error", err)
			return
		}

		respCh <- &resp

		filterUrls := func(urls []dto.ScrapedUrl) []string {
			filtered := make(map[string]struct{}, len(urls))
			for _, url := range urls {
				zap.S().
					Debugw("Checking url", "url", url.FinalUrl, "domain", domain)
				if url.IsUseful(resp.PartialBody.FinalUrl) {
					filtered[url.FinalUrl] = struct{}{}
				}
			}

			result := make([]string, 0, len(filtered))
			for key := range filtered {
				result = append(result, key)
			}
			return result
		}

		urls := filterUrls(resp.PartialBody.Parsed.Urls)
		zap.S().Debugw("Filtered urls", "count", len(urls))

		request := ev.Request

		request.ExecutionMode = dto.StrategySingle

		chs := make([]chan *dto.ScraperResponse, len(urls))
		for i := range chs {
			chs[i] = make(chan *dto.ScraperResponse)
		}

		for i, url := range urls {
			request.Url = url
			// TODO(nrydanov): Do there smth better
			serializedBody, _ := json.Marshal(request)
			err := eh.state.SaveRequestBody(
				ctx,
				ev.RequestId,
				serializedBody,
				domain,
			)
			if err != nil {
				logger.Errorw(
					"Error while saving request body", "error", err,
				)
				continue
			}
			requestId := uuid.New()

			err = eh.eventProvider.FireIncomingRequest(zap.L().Sugar(),
				&IncomingRequestEvent{
					RequestId: requestId,
					Domain:    domain,
					Request:   request,
					RespCh:    chs[i],
				})
			if err != nil {
				logger.Errorw(
					"Error while firing crawler request", "error", err,
				)
			}
		}

		fanIn := channels.FanIn(ctx, channels.ConvertReadOnly(chs)...)

		for {
			select {
			case <-ctx.Done():
				return
			case resp, opened := <-fanIn:
				if !opened {
					return
				}
				respCh <- resp
			}
		}
	})
	if err != nil {
		return err
	}

	for cr := range respCh {
		ev.RespCh <- cr
	}
	return nil
}
