package eventprocessing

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
	"crawler/pkg/errors"
	"crawler/pkg/models"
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
	robots *robotstxt.RobotsData,
) models.ExecutorResponse

func GetHandler(
	mode models.ExecutionMode,
) (ExecutionHandler, error) {
	switch mode {
	case models.StrategySingle:
		return singleHandler, nil
	case models.StrategyWV:
		return webVerificationHandler, nil
	case models.StrategyLLM:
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
	robots *robotstxt.RobotsData,
) models.ExecutorResponse {
	var err error

	middlewareCh := make(chan models.ExecutorResponse)

	if err = ep.pubsub.Subscribe(logger, ctx, fmt.Sprintf(
		"%s:%s:%s",
		s.CrawlingPrefix,
		ev.RequestID,
		s.RedisResponsePostfix,
	), func(msg []byte) {
		defer close(middlewareCh)
		resp, err := ep.handlePubsubMessage(ctx, logger, msg, ev.RequestID)
		if err != nil {
			logger.Errorw("Error while handling pubsub message", "error", err)
			return
		}

		middlewareCh <- models.ExecutorResponse{
			Responses: []models.ScrapeResponse{*resp},
		}
	}); err != nil {
		logger.Errorw("Error while subscribing to response", "error", err)
		return models.ExecutorResponse{Error: errors.NewPubsubProviderError(
			"Error while subscribing to response",
			nil,
			err,
		)}
	}

	if err := ep.emitScraperRequest(ctx, logger, ev, robots); err != nil {
		logger.Debugw("Error while emitting scraper request", "error", err)
		return models.ExecutorResponse{Error: err}
	} else {
		logger.Debug("Scraper request is emitted")
	}
	select {
	case <-ctx.Done():
		logger.Error("Response subscription is expired, returning an error")
		return models.ExecutorResponse{Error: errors.NewExecutorTimeoutError(
			"Response subscription is expired",
			nil,
		)}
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
	robots *robotstxt.RobotsData,
) models.ExecutorResponse {
	var err error

	parsedUrls := []models.ScrapedURL{{FinalURL: ev.Domain}}

	processedUrls := make(map[string]struct{})
	var responses []models.ScrapeResponse
	for {
		zap.S().
			Debugw("Started new stage of scraping", "n_responses", len(responses))
		var filteredUrls []models.ScrapedURL
		if len(responses) == 0 {
			filteredUrls = parsedUrls
		} else {
			url, err := url.Parse(responses[0].FinalUrl)
			if err != nil {
				logger.Errorw("Error while parsing url", "error", err)
				return models.ExecutorResponse{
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
				return models.ExecutorResponse{
					Responses: responses,
					Error:     err,
				}
			}
		}
		filteredUrls = functools.Filter(
			filteredUrls,
			func(url models.ScrapedURL) bool {
				ok, err := ep.checkRobotsTxt(
					logger,
					*robots,
					url.FinalURL,
					ev.Request.HeadlessStrategy,
				)
				return ok && err == nil
			},
		)
		zap.S().
			Debugw("The number of URLs after checking robots.txt restrictions", "count", len(filteredUrls))
		filteredUrls = functools.Filter(
			filteredUrls,
			func(url models.ScrapedURL) bool {
				_, ok := processedUrls[url.FinalURL]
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
			slices.SortFunc(filteredUrls, func(a, b models.ScrapedURL) int {
				return len(a.FinalURL) - len(b.FinalURL)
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
			func(u models.ScrapedURL) string { return u.FinalURL },
		), ev)
		if err != nil {
			logger.Errorw("Error while emitting requests", "error", err)
			return models.ExecutorResponse{
				Responses: responses,
				Error:     err,
			}
		}
		processed := channels.Map(
			ctx,
			scraped,
			8,
			func(r models.ExecutorResponse) models.ScrapeResponse {
				return r.Responses[0]
			},
		)

		parsedUrls = []models.ScrapedURL{}
		for r := range processed {
			responses = append(responses, r)
			parsedUrls = append(
				parsedUrls,
				r.Parsed.Urls...)
			processedUrls[r.FinalUrl] = struct{}{}
		}

	}

	if err != nil {
		return models.ExecutorResponse{Error: err}
	}

	return models.ExecutorResponse{
		Responses: responses,
	}
}

func (ep *EventProcessor) performURLSelection(
	logger *zap.SugaredLogger,
	ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
	processedUrls map[string]struct{},
	urls []string,
) []string {
	filteredUrls := functools.Filter(urls, func(url string) bool {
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

	filteredUrls = functools.Filter(filteredUrls, func(cand string) bool {
		_, err := url.Parse(cand)
		return err == nil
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

	urlsLeft := max(0, ev.Request.MaxUsefulUrls-len(processedUrls))

	filteredUrls = filteredUrls[:min(urlsLeft, len(filteredUrls))]
	zap.S().
		Debugw("Extracted useful urls", "count", len(filteredUrls), "urls", filteredUrls)

	return filteredUrls
}

func llmHandler(
	ep *EventProcessor,
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
) models.ExecutorResponse {
	// Preconditions
	if !ep.llmProcessor.Available() {
		return models.ExecutorResponse{
			Error: errors.NewFeatureError(
				"llm_not_enabled",
				"LLM processor is disabled at startup",
				nil,
			),
		}
	}
	var err error

	parsedUrls := []string{ev.Domain}
	processedUrls := make(map[string]struct{})
	var responses []models.ScrapeResponse
	for {
		zap.S().
			Debugw("Started new stage of scraping", "n_responses", len(responses))
		if len(responses) >= ev.Request.MaxUsefulUrls ||
			len(responses) >= config.C.Executor.UsefulUrlsLimit {
			break
		}
		var filteredUrls []string
		// NOTE(nrydanov): If there are no responses, we should not filter
		if len(responses) == 0 {
			filteredUrls = parsedUrls
		} else {
			filteredUrls = ep.performURLSelection(
				logger,
				ev,
				robots,
				processedUrls,
				parsedUrls,
			)
			// NOTE(nrydanov): This condition is required to avoid request
			// without candidates
			if len(filteredUrls) != 0 {
				filteredUrls, err = ep.llmProcessor.ExtractUsefulUrls(
					ctx,
					ev.Request.LLMOptions.URLSelectionOptions.Prompt,
					ev.Request.LLMOptions.Model,
					ev.Request.LLMOptions.URLSelectionOptions.Schema,
					filteredUrls,
				)
				if err != nil {
					logger.Errorw("Error while extracting useful urls", "error", err)
					return models.ExecutorResponse{
						Responses: responses,
						Error:     errors.NewUnexpectedError("Error while extracting useful urls", nil, err),
					}
				}
			}
			if len(filteredUrls) == 0 {
				break
			}
		}
		scraped, err := ep.emitIncomingRequests(ctx, logger, filteredUrls, ev)
		if err != nil {
			logger.Errorw("Error while emitting requests", "error", err)
			return models.ExecutorResponse{
				Responses: responses,
				Error: errors.NewUnexpectedError(
					"Error while emitting requests",
					nil,
					err,
				),
			}
		}
		// TODO(nrydanov): Remove control flow from here as it's awful
		var processed <-chan models.ScrapeResponse
		processed = channels.Map(
			ctx,
			scraped,
			1,
			func(r models.ExecutorResponse) models.ScrapeResponse {
				if len(r.Responses) == 0 {
					return models.ScrapeResponse{}
				}
				return r.Responses[0]
			},
		)

		if ev.Request.LLMOptions.GroupingStrategy == models.GroupingStrategyPage {
			processed = channels.Map(
				ctx,
				processed,
				config.C.Executor.TaskParallelism,
				func(r models.ScrapeResponse) models.ScrapeResponse {
					if r.Parsed.FullText == "" {
						return r
					}
					resp, err := ep.llmProcessor.Process(
						ctx,
						ev.Request.LLMOptions.PageProcessingOptions.Prompt,
						ev.Request.LLMOptions.Model,
						ev.Request.LLMOptions.PageProcessingOptions.Schema,
						r.Parsed.FullText,
					)
					if err != nil {
						errorData := map[string]any{
							"error": "Failed to process page",
							"error_repr": fmt.Sprintf(
								"Failed to process page, error: %v",
								err,
							),
						}
						marshalled, err := json.Marshal(errorData)
						if err != nil {
							logger.Errorw(
								"Error while marshalling error data",
								"error",
								err,
							)
						}
						r.TaskResult = json.RawMessage(marshalled)
					} else {
						r.TaskResult = resp
					}
					return r
				},
			)
		}
		parsedUrls = []string{}
		for r := range processed {
			responses = append(responses, r)
			parsedUrls = append(
				parsedUrls,
				functools.Map(
					r.Parsed.Urls,
					func(u models.ScrapedURL) string {
						return u.FinalURL
					})...)
			processedUrls[r.FinalUrl] = struct{}{}
		}

	}

	// TODO(nrydanov): Remove control flow from here as it's awful
	var taskResults []json.RawMessage
	switch ev.Request.LLMOptions.GroupingStrategy {
	case models.GroupingStrategyPage:
		zap.S().Debugw("Using page reduction strategy")
		taskResults = functools.Map(
			responses,
			func(r models.ScrapeResponse) json.RawMessage {
				return r.TaskResult
			},
		)
	case models.GroupingStrategyChunk:
		zap.S().Debugw("Using chunk reduction strategy")
		chunks := llm.CreateChunkStream(
			ctx,
			responses,
			ev.Request.LLMOptions.ChunkSize,
		)
		resultStream := channels.Map(
			ctx,
			chunks,
			config.C.Executor.TaskParallelism,
			func(chunk string) models.LLMResponse {
				zap.S().Debugw("Sending chunk to LLM", "chunk", chunk[:10])
				response, err := ep.llmProcessor.Process(
					ctx,
					ev.Request.LLMOptions.PageProcessingOptions.Prompt,
					ev.Request.LLMOptions.Model,
					ev.Request.LLMOptions.PageProcessingOptions.Schema,
					chunk,
				)
				if err != nil {
					errorData := map[string]any{
						"error": "Failed to process page",
						"error_repr": fmt.Sprintf(
							"Failed to process page, error: %v",
							err,
						),
					}
					marshalled, err := json.Marshal(errorData)
					if err != nil {
						logger.Errorw(
							"Error while marshalling error data",
							"error",
							err,
						)
					}
					return marshalled
				}
				return response
			},
		)
		for r := range resultStream {
			taskResults = append(taskResults, r)
		}
	}
	analysis, err := ep.llmProcessor.Process(
		ctx,
		ev.Request.LLMOptions.ResultProcessingOptions.Prompt,
		ev.Request.LLMOptions.Model,
		ev.Request.LLMOptions.ResultProcessingOptions.Schema,
		strings.Join(
			functools.Map(taskResults, func(r json.RawMessage) string {
				return string(r)
			}),
			"\n",
		),
	)
	if err != nil {
		zap.S().Errorw("Error while processing LLM results", "error", err)
		err = errors.NewUnexpectedError(
			"Error while processing LLM results",
			nil,
			err,
		)
	}

	return models.ExecutorResponse{
		Responses:  responses,
		TaskResult: analysis,
		Error:      err,
	}
}
