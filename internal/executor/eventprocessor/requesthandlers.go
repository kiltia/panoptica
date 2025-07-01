package eventprocessor

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/url"
	"slices"
	"strings"

	"crawler/internal/executor/config"
	"crawler/internal/executor/llm"
	"crawler/internal/executor/messaging"
	s "crawler/internal/executor/state"
	"crawler/pkg/dto"
	"crawler/pkg/errors"
	"crawler/pkg/urls"
	"crawler/pkg/util/channels"
	"crawler/pkg/util/functools"

	"github.com/temoto/robotstxt"
	"go.uber.org/zap"
)

type ExecutionHandler func(
	ep *EventProcessor,
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev messaging.IncomingRequestEvent,
) dto.ExecutorResponse

func GetHandler(
	mode dto.ExecutionMode,
) (ExecutionHandler, error) {
	switch mode {
	case dto.StrategySingle:
		return singleHandler, nil
	case dto.StrategyWV:
		return webVerificationHandler, nil
	case dto.StrategyLLM:
		return llmHandler, nil
	default:
		zap.S().Warnw("Unexpected execution mode", "mode", mode)
		return nil, errors.NewUnexpectedError("Unexpected execution mode", nil)
	}
}

func singleHandler(
	ep *EventProcessor,
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev messaging.IncomingRequestEvent,
) dto.ExecutorResponse {
	var err error
	key := fmt.Sprintf(
		"%s:%s:%s",
		s.CrawlingPrefix,
		ev.RequestId,
		s.RedisResponsePostfix,
	)

	var robots *robotstxt.RobotsData
	if ev.Request.SkipRobotsCheck {
		robots = &robotstxt.RobotsData{}
	} else {
		robots, err = ep.getRobotsTxt(ev.Domain)
		if err != nil {
			logger.Debugw("Error while getting robots.txt", "error", err)
			robots = &robotstxt.RobotsData{}
		}
	}

	middlewareCh := make(chan dto.ExecutorResponse)

	err = ep.pubsub.Subscribe(logger, ctx, key, func(msg []byte) {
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
		return dto.ExecutorResponse{}
	}

	if ok, err := ep.emitScraperRequest(ctx, logger, ev, robots); err != nil {
		logger.Debugw("Error while submitting request", "error", err)
		return dto.ExecutorResponse{}
	} else if !ok {
		zap.S().Debug("Request is disallowed, sending response with error")
		return dto.ExecutorResponse{
			Responses: []dto.ScrapeResponse{
				{
					Error: errors.NewDisallowedError(nil),
				},
			},
		}
	}

	select {
	case <-ctx.Done():
		logger.Error("Response subscription is expired, returning an error")
		return dto.ExecutorResponse{Error: errors.NewHeadlessTimeoutError(
			"Response subscription is expired", nil)}
	case resp := <-middlewareCh:
		logger.Debug("Handler got response from subscription")
		return resp
	}
}

func webVerificationHandler(
	ep *EventProcessor,
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev messaging.IncomingRequestEvent,
) dto.ExecutorResponse {
	var err error

	var robots *robotstxt.RobotsData
	if ev.Request.SkipRobotsCheck {
		robots = &robotstxt.RobotsData{}
	} else {
		robots, err = ep.getRobotsTxt(ev.Domain)
		if err != nil {
			logger.Debugw("Error while getting robots.txt", "error", err)
			robots = &robotstxt.RobotsData{}
		}
	}

	parsedUrls := []dto.ScrapedUrl{{FinalUrl: ev.Domain}}

	processedUrls := make(map[string]struct{})
	var responses []dto.ScrapeResponse
	for {
		zap.S().
			Debugw("Started new stage of scraping", "n_responses", len(responses))
		var filteredUrls []dto.ScrapedUrl
		if len(responses) == 0 {
			filteredUrls = parsedUrls
		} else {
			url, err := url.Parse(responses[0].FinalUrl)
			if err != nil {
				logger.Errorw("Error while parsing url", "error", err)
				return dto.ExecutorResponse{
					Responses: responses,
					Error:     err,
				}

			}
			filteredUrls = urls.ExtractUsefulUrls(
				url,
				parsedUrls,
			)
			zap.S().Debugw("The number of URLs after useful URLs extraction", "count", len(filteredUrls))

			if err != nil {
				logger.Errorw("Error while extracting useful urls", "error", err)
				return dto.ExecutorResponse{
					Responses: responses,
					Error:     err,
				}
			}
		}
		filteredUrls = functools.Filter(
			filteredUrls,
			func(url dto.ScrapedUrl) bool {
				ok, err := ep.checkRobotsTxt(
					logger,
					*robots,
					url.FinalUrl,
					ev.Request.HeadlessStrategy,
				)
				return ok && err == nil
			},
		)
		zap.S().
			Debugw("The number of URLs after checking robots.txt restrictions", "count", len(filteredUrls))
		filteredUrls = functools.Filter(
			filteredUrls,
			func(url dto.ScrapedUrl) bool {
				_, ok := processedUrls[url.FinalUrl]
				return !ok
			},
		)
		zap.S().
			Debugw("The number of URLs after removing already processed URLs", "count", len(filteredUrls))

		if !config.C.Executor.StableUsefulUrls {
			rand.Shuffle(len(filteredUrls), func(i, j int) {
				filteredUrls[i], filteredUrls[j] = filteredUrls[j], filteredUrls[i]
			})
		} else {
			slices.SortFunc(filteredUrls, func(a, b dto.ScrapedUrl) int {
				return len(a.FinalUrl) - len(b.FinalUrl)
			})
		}

		filteredUrls = filteredUrls[:min(ev.Request.MaxUsefulUrls-len(processedUrls), len(filteredUrls))]
		zap.S().
			Debugw("The number of URLs after max useful URLs limit", "count", len(filteredUrls))
		if len(filteredUrls) == 0 {
			zap.S().
				Debugw("No more useful urls found or its number reached the limit.")
			break
		}
		zap.S().
			Debugw("Extracted useful urls", "count", len(filteredUrls), "urls", filteredUrls)
		scraped, err := ep.emitIncomingRequests(ctx, logger, functools.Map(
			filteredUrls,
			func(u dto.ScrapedUrl) string { return u.FinalUrl },
		), ev)
		if err != nil {
			logger.Errorw("Error while emitting requests", "error", err)
			return dto.ExecutorResponse{
				Responses: responses,
				Error:     err,
			}
		}
		processed := channels.Map(
			ctx, scraped, 8, func(r dto.ExecutorResponse) dto.ScrapeResponse {
				return r.Responses[0]
			},
		)

		parsedUrls = []dto.ScrapedUrl{}
		for r := range processed {
			responses = append(responses, r)
			parsedUrls = append(
				parsedUrls,
				r.Parsed.Urls...)
			processedUrls[r.FinalUrl] = struct{}{}
		}

	}

	if err != nil {
		return dto.ExecutorResponse{Error: err}
	}

	return dto.ExecutorResponse{
		Responses: responses,
	}
}

func llmHandler(
	ep *EventProcessor,
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev messaging.IncomingRequestEvent,
) dto.ExecutorResponse {
	// Preconditions
	if !ep.llmProcessor.Available() {
		return dto.ExecutorResponse{
			Error: errors.NewBadRequestError(
				"unexpected",
				"LLM processor is disabled at startup",
				nil,
			),
		}
	}
	var model string
	var err error
	if ev.Request.LLMOptions.Model != "" {
		model = ev.Request.LLMOptions.Model
	} else {
		model = "gemini-2.0-flash"
	}

	var robots *robotstxt.RobotsData
	if ev.Request.SkipRobotsCheck {
		robots = &robotstxt.RobotsData{}
	} else {
		robots, err = ep.getRobotsTxt(ev.Domain)
		if err != nil {
			logger.Debugw("Error while getting robots.txt", "error", err)
			robots = &robotstxt.RobotsData{}
		}
	}

	parsedUrls := []string{ev.Domain}
	processedUrls := make(map[string]struct{})
	var responses []dto.ScrapeResponse
	for {
		zap.S().
			Debugw("Started new stage of scraping", "n_responses", len(responses))
		var filteredUrls []string
		if len(responses) == 0 {
			filteredUrls = parsedUrls
		} else {
			filteredUrls, err = ep.llmProcessor.ExtractUsefulUrls(
				ctx,
				ev.Request.LLMOptions.URLSelectionOptions.Prompt,
				model,
				ev.Request.LLMOptions.URLSelectionOptions.Schema,
				parsedUrls,
			)
			if err != nil {
				logger.Errorw("Error while extracting useful urls", "error", err)
				return dto.ExecutorResponse{
					Responses: responses,
					Error:     err,
				}
			}
		}
		filteredUrls = functools.Filter(filteredUrls, func(url string) bool {
			ok, err := ep.checkRobotsTxt(
				logger,
				*robots,
				url,
				ev.Request.HeadlessStrategy,
			)
			return ok && err == nil
		})
		filteredUrls = functools.Filter(filteredUrls, func(url string) bool {
			_, ok := processedUrls[url]
			return !ok
		})

		if !config.C.Executor.StableUsefulUrls {
			rand.Shuffle(len(filteredUrls), func(i, j int) {
				filteredUrls[i], filteredUrls[j] = filteredUrls[j], filteredUrls[i]
			})
		} else {
			slices.SortFunc(filteredUrls, func(a, b string) int {
				return len(a) - len(b)
			})
		}

		filteredUrls = filteredUrls[:min(ev.Request.MaxUsefulUrls-len(processedUrls), len(filteredUrls))]
		if len(filteredUrls) == 0 {
			break
		}
		zap.S().
			Debugw("Extracted useful urls", "count", len(filteredUrls), "urls", filteredUrls)
		scraped, err := ep.emitIncomingRequests(ctx, logger, filteredUrls, ev)
		if err != nil {
			logger.Errorw("Error while emitting requests", "error", err)
			return dto.ExecutorResponse{
				Responses: responses,
				Error:     err,
			}
		}
		// TODO(nrydanov): Remove control flow from here as it's awful
		var processed <-chan dto.ScrapeResponse
		switch ev.Request.LLMOptions.ReductionStrategy {
		case dto.ReductionStrategyPage:
			processed = channels.Map(
				ctx,
				scraped,
				8,
				func(r dto.ExecutorResponse) dto.ScrapeResponse {
					resp, err := ep.llmProcessor.Process(
						ctx,
						ev.Request.LLMOptions.PageProcessingOptions.Prompt,
						model,
						ev.Request.LLMOptions.PageProcessingOptions.Schema,
						r.Responses[0].Parsed.FullText,
					)
					if err != nil {
						r.Responses[0].TaskResult = []byte(err.Error())
					} else {
						r.Responses[0].TaskResult = resp
					}
					return r.Responses[0]
				},
			)

		case dto.ReductionStrategyChunk:
			processed = channels.Map(
				ctx,
				scraped,
				8,
				func(r dto.ExecutorResponse) dto.ScrapeResponse {
					return r.Responses[0]
				},
			)
		}
		// TODO(nrydanov): Replace a magic number with some configurable value
		parsedUrls = []string{}
		for r := range processed {
			responses = append(responses, r)
			parsedUrls = append(
				parsedUrls,
				functools.Map(
					r.Parsed.Urls,
					func(u dto.ScrapedUrl) string {
						return u.FinalUrl
					})...)
			processedUrls[r.FinalUrl] = struct{}{}
		}

	}

	// TODO(nrydanov): Remove control flow from here as it's awful
	var analysis dto.LLMResponse
	switch ev.Request.LLMOptions.ReductionStrategy {
	case dto.ReductionStrategyPage:
		zap.S().Debugw("Using page reduction strategy")
		taskResults := functools.Map(
			responses,
			func(r dto.ScrapeResponse) json.RawMessage {
				return r.TaskResult
			},
		)
		analysis, err = ep.llmProcessor.Process(
			ctx,
			ev.Request.LLMOptions.ResultProcessingOptions.Prompt,
			model,
			ev.Request.LLMOptions.ResultProcessingOptions.Schema,
			strings.Join(
				functools.Map(taskResults, func(r json.RawMessage) string {
					return string(r)
				}),
				"\n",
			),
		)
	case dto.ReductionStrategyChunk:
		zap.S().Debugw("Using chunk reduction strategy")
		chunks := llm.CreateChunkStream(
			ctx,
			responses,
			ev.Request.LLMOptions.ChunkSize,
		)
		resultStream := channels.Map(
			ctx, chunks, 8, func(chunk string) dto.LLMResponse {
				zap.S().Debugw("Sending chunk to LLM", "chunk", chunk[:10])
				response, _ := ep.llmProcessor.Process(
					ctx,
					ev.Request.LLMOptions.PageProcessingOptions.Prompt,
					model,
					ev.Request.LLMOptions.PageProcessingOptions.Schema,
					chunk,
				)
				return response
			},
		)
		var taskResults []dto.LLMResponse
		for r := range resultStream {
			taskResults = append(taskResults, r)
		}
		analysis, err = ep.llmProcessor.Process(
			ctx,
			ev.Request.LLMOptions.ResultProcessingOptions.Prompt,
			model,
			ev.Request.LLMOptions.ResultProcessingOptions.Schema,
			strings.Join(
				functools.Map(taskResults, func(r dto.LLMResponse) string {
					return string(r)
				}),
				"\n",
			),
		)
		if err != nil {
			zap.S().Errorw("Error while processing LLM results", "error", err)
		}
	}

	return dto.ExecutorResponse{
		Responses:  responses,
		TaskResult: analysis,
		Error:      err,
	}
}
