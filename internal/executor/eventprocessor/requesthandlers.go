package eventprocessor

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/url"
	"slices"

	"crawler/internal/executor/config"
	"crawler/internal/executor/messaging"
	s "crawler/internal/executor/state"
	"crawler/pkg/dto"
	"crawler/pkg/errors"
	"crawler/pkg/urls"
	"crawler/pkg/util/channels"

	"go.uber.org/zap"
)

type ExecutionHandler func(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *messaging.IncomingRequestEvent,
) (dto.ExecutorResponse, error)

func (eh *EventProcessor) GetHandler(
	mode dto.ExecutionMode,
) (ExecutionHandler, error) {
	switch mode {
	case dto.StrategySingle:
		return eh.singleHandler, nil
	case dto.StrategyWV:
		return eh.webVerificationHandler, nil
	case dto.StrategyLLM:
		return eh.llmHandler, nil
	default:
		zap.S().Warnw("Unexpected execution mode", "mode", mode)
		return nil, errors.NewUnexpectedError("Unexpected execution mode", nil)
	}
}

func (ep *EventProcessor) singleHandler(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *messaging.IncomingRequestEvent,
) (dto.ExecutorResponse, error) {
	key := fmt.Sprintf(
		"%s:%s:%s",
		s.CrawlingPrefix,
		ev.RequestId,
		s.RedisResponsePostfix,
	)

	middlewareCh := make(chan dto.ExecutorResponse)

	err := ep.pubsub.Subscribe(logger, ctx, key, func(msg []byte) {
		defer close(middlewareCh)
		resp, err := ep.handlePubsubMessage(ctx, logger, msg, ev.RequestId)
		if err != nil {
			logger.Errorw("Error while handling pubsub message", "error", err)
			return
		}

		middlewareCh <- dto.ExecutorResponse{
			Responses: []dto.ScrapeResponse{*resp},
		}
	})
	if err != nil {
		logger.Errorw("Error while subscribing to response", "error", err)
		return dto.ExecutorResponse{}, err
	}

	if ok, err := ep.emitRequestChecked(ctx, logger, ev); err != nil {
		logger.Debugw("Error while submitting request", "error", err)
		return dto.ExecutorResponse{}, err
	} else if !ok {
		zap.S().Debug("Request is disallowed, sending response with error")
		return dto.ExecutorResponse{
			Responses: []dto.ScrapeResponse{
				{
					Error: errors.NewDisallowedError(nil),
				},
			},
		}, nil
	}

	select {
	case <-ctx.Done():
		logger.Error("Response subscription is expired, returning an error")
		return dto.ExecutorResponse{}, errors.NewHeadlessTimeoutError(
			"Response subscription is expired",
			nil,
		)
	case resp := <-middlewareCh:
		logger.Debug("Handler got response from subscription")
		return resp, nil
	}
}

func (ep *EventProcessor) webVerificationHandler(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *messaging.IncomingRequestEvent,
) (dto.ExecutorResponse, error) {
	key := fmt.Sprintf(
		"%s:%s:%s",
		s.CrawlingPrefix,
		ev.RequestId,
		s.RedisResponsePostfix,
	)

	middlewareCh := make(chan dto.ExecutorResponse)

	err := ep.pubsub.Subscribe(logger, ctx, key, func(msg []byte) {
		defer close(middlewareCh)

		resp, err := ep.handlePubsubMessage(ctx, logger, msg, ev.RequestId)
		if err != nil {
			logger.Errorw("Error while handling pubsub message", "error", err)
			return
		}

		middlewareCh <- dto.ExecutorResponse{
			Responses: []dto.ScrapeResponse{*resp},
		}

		parsedUrl, err := url.Parse(resp.FinalUrl)
		if err != nil {
			logger.Errorw("Error while parsing url", "error", err)
			return
		}

		filteredUrls := urls.ExtractUsefulUrls(
			parsedUrl,
			resp.Parsed.Urls,
		)

		if !config.C.Executor.StableUsefulUrls {
			rand.Shuffle(len(filteredUrls), func(i, j int) {
				filteredUrls[i], filteredUrls[j] = filteredUrls[j], filteredUrls[i]
			})
		} else {
			slices.SortFunc(filteredUrls, func(a, b string) int {
				return len(a) - len(b)
			})
		}

		filteredUrls = filteredUrls[:min(config.C.Executor.MaxUsefulUrls, len(filteredUrls))]

		zap.S().Debugw("Filtered urls", "count", len(filteredUrls))

		fanIn, err := ep.emitRequests(ctx, logger, filteredUrls, ev)
		if err != nil {
			logger.Errorw("Error while emitting requests", "error", err)
			return
		}

		for {
			select {
			case <-ctx.Done():
				return
			case resp, opened := <-fanIn:
				if !opened {
					return
				}
				middlewareCh <- resp
			}
		}
	})
	if err != nil {
		logger.Errorw("Error while subscribing to response", "error", err)
		return dto.ExecutorResponse{}, err
	}

	if ok, err := ep.emitRequestChecked(ctx, logger, ev); err != nil {
		logger.Errorw("Error while emitting scraper request", "error", err)
		return dto.ExecutorResponse{}, err
	} else if !ok {
		return dto.ExecutorResponse{
			Error: errors.NewDisallowedError(nil),
		}, nil
	}

	var responses []dto.ScrapeResponse
	for cr := range middlewareCh {
		responses = append(responses, cr.Responses...)
	}

	return dto.ExecutorResponse{
		Responses: responses,
	}, nil
}

func (ep *EventProcessor) llmHandler(
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev *messaging.IncomingRequestEvent,
) (dto.ExecutorResponse, error) {
	key := fmt.Sprintf(
		"%s:%s:%s",
		s.CrawlingPrefix,
		ev.RequestId,
		s.RedisResponsePostfix,
	)

	if !ep.llmProcessor.Available() {
		return dto.ExecutorResponse{
			Error: errors.NewBadRequestError(
				"unexpected",
				"LLM processor is disabled at startup",
				nil,
			),
		}, nil
	}

	middlewareCh := make(chan dto.ExecutorResponse)

	err := ep.pubsub.Subscribe(logger, ctx, key, func(msg []byte) {
		defer close(middlewareCh)

		resp, err := ep.handlePubsubMessage(ctx, logger, msg, ev.RequestId)
		if err != nil {
			logger.Errorw("Error while handling pubsub message", "error", err)
			return
		}

		middlewareCh <- dto.ExecutorResponse{
			Responses: []dto.ScrapeResponse{*resp},
		}

		filteredUrls, err := ep.llmProcessor.ExtractUsefulUrls(
			ctx,
			ev.Request.LLMOptions.UrlSelectionOptions.Prompt,
			ev.Request.LLMOptions.Model,
			resp.Parsed.Urls,
		)
		if err != nil {
			logger.Errorw("Error while extracting useful urls", "error", err)
			return
		}

		if !config.C.Executor.StableUsefulUrls {
			rand.Shuffle(len(filteredUrls), func(i, j int) {
				filteredUrls[i], filteredUrls[j] = filteredUrls[j], filteredUrls[i]
			})
		} else {
			slices.SortFunc(filteredUrls, func(a, b string) int {
				return len(a) - len(b)
			})
		}

		filteredUrls = filteredUrls[:min(config.C.Executor.MaxUsefulUrls, len(filteredUrls))]

		zap.S().Debugw("Filtered urls", "count", len(filteredUrls))

		fanIn, err := ep.emitRequests(ctx, logger, filteredUrls, ev)
		if err != nil {
			logger.Errorw("Error while emitting requests", "error", err)
			return
		} else {
			logger.Debugw("Requests emitted", "count", len(filteredUrls))
		}

		for {
			select {
			case <-ctx.Done():
				return
			case resp, opened := <-fanIn:
				if !opened {
					return
				}
				middlewareCh <- resp
			}
		}
	})
	if err != nil {
		logger.Errorw("Error while subscribing to response", "error", err)
		return dto.ExecutorResponse{}, err
	}

	if ok, err := ep.emitRequestChecked(ctx, logger, ev); err != nil {
		logger.Errorw("Error while emitting scraper request", "error", err)
		return dto.ExecutorResponse{}, err
	} else if !ok {
		return dto.ExecutorResponse{
			Error: errors.NewDisallowedError(nil),
		}, nil
	}

	// NOTE(nrydanov): As pointers are passed, we don't need output stream
	// and can use responses slice instead.
	mapped := channels.Map(
		ctx,
		middlewareCh,
		1,
		func(r dto.ExecutorResponse) dto.ScrapeResponse {
			resp := r.Responses[0]
			resp.TaskResult, _ = ep.llmProcessor.MapPage(
				ctx,
				ev.Request.LLMOptions.PageProcessingOptions.Prompt,
				ev.Request.LLMOptions.Model,
				resp.Parsed.FullText,
				nil,
			)
			return resp
		},
	)

	var responses []dto.ScrapeResponse
	var taskResults []map[string]any
	for r := range mapped {
		responses = append(responses, r)
		taskResults = append(taskResults, r.TaskResult)
	}

	analysis, err := ep.llmProcessor.ReduceTaskResults(
		ctx,
		ev.Request.LLMOptions.ResultProcessingOptions.Prompt,
		ev.Request.LLMOptions.Model,
		nil,
		taskResults,
	)
	if err != nil {
		return dto.ExecutorResponse{}, err
	}

	return dto.ExecutorResponse{
		Responses:  responses,
		TaskResult: analysis,
	}, nil
}
