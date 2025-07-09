package eventprocessing

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"net/url"
	"slices"
	"strings"

	"crawler/internal/executor/config"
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
	processedUrls map[string]models.ScrapeResponse,
	urls []string,
) []string {
	// NOTE(nrydanov): It is okay to perform this check even if we passed
	// parse_rebots_txt=false, because robots is empty in this case.
	filteredUrls := functools.Filter(urls, func(url string) bool {
		ok, err := ep.checkRobotsTxt(
			logger,
			*robots,
			url,
			ev.Request.HeadlessStrategy,
		)
		return ok && err == nil
	})
	// NOTE(nrydanov): Filter out already processed URLs
	filteredUrls = functools.Filter(filteredUrls, func(url string) bool {
		_, ok := processedUrls[url]
		return !ok
	})

	// NOTE(nrydanov): Filter out URLs that can't be parsed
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

	zap.S().
		Debugw("Extracted useful urls", "count", len(filteredUrls), "urls", filteredUrls)

	return filteredUrls
}

func processLLMTask(
	ctx context.Context,
	logger *zap.SugaredLogger,
	ep *EventProcessor,
	ev messaging.IncomingRequestEvent,
	responses []models.ScrapeResponse,
) ([]models.TaskResult, models.TaskResult, error) {
	type chunk struct {
		Url       string
		ChunkData string
	}
	var chunks <-chan chunk
	switch ev.Request.LLMOptions.GroupingStrategy {
	case models.GroupingStrategyPage:
		chunks = channels.Map(
			ctx,
			channels.Stream(ctx, responses),
			config.C.Executor.TaskParallelism,
			func(r models.ScrapeResponse) chunk {
				return chunk{
					Url:       r.FinalUrl,
					ChunkData: r.Parsed.FullText,
				}
			},
		)
	case models.GroupingStrategyChunk:
		createChunkStream := func(
			responses []models.ScrapeResponse,
			chunkSize int,
		) <-chan chunk {
			out := make(chan chunk)
			go func() {
				defer close(out)
				var content []byte
				for _, r := range responses {
					content = append(content, r.Parsed.FullText...)
				}
				for i := 0; i < len(content); i += chunkSize {
					out <- chunk{ChunkData: string(content[i:min(i+chunkSize, len(content))])}
				}
			}()
			return out
		}
		chunks = createChunkStream(responses, ev.Request.LLMOptions.ChunkSize)

	}
	mapper := func(chunk chunk) models.TaskResult {
		if chunk.ChunkData == "" {
			return models.TaskResult{URL: chunk.Url}
		}
		resp, err := ep.llmProcessor.Process(
			ctx,
			ev.Request.LLMOptions.PageProcessingOptions.Prompt,
			ev.Request.LLMOptions.Model,
			ev.Request.LLMOptions.PageProcessingOptions.Schema,
			chunk.ChunkData,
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
			return models.TaskResult{
				URL:    chunk.ChunkData,
				Result: json.RawMessage(marshalled),
			}
		} else {
			return models.TaskResult{URL: chunk.Url, Result: resp}
		}
	}
	processed := channels.Map(
		ctx,
		chunks,
		config.C.Executor.TaskParallelism,
		mapper,
	)
	var results []models.TaskResult
	for r := range processed {
		results = append(results, r)
	}
	analysis, err := ep.llmProcessor.Process(
		ctx,
		ev.Request.LLMOptions.ResultProcessingOptions.Prompt,
		ev.Request.LLMOptions.Model,
		ev.Request.LLMOptions.ResultProcessingOptions.Schema,
		strings.Join(
			functools.Map(results, func(r models.TaskResult) string {
				return string(r.Result)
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
	return results, models.TaskResult{Result: analysis}, err
}

type TraversedUrls = map[string]models.ScrapeResponse

func traversePage(
	ep *EventProcessor,
	ctx context.Context,
	logger *zap.SugaredLogger,
	ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
) ([]models.ScrapeResponse, TraversedUrls, error) {
	logger.Debugw("Started traversing page")
	parsedUrls := []string{ev.Domain}
	traversedUrls := make(TraversedUrls)
	var err error
	var responses []models.ScrapeResponse
	for d := range ev.Request.Depth {
		zap.S().
			Debugw(
				"Started new stage of scraping",
				"n_responses",
				len(responses),
				"depth",
				d,
			)
		if len(responses) >= config.C.Executor.UrlsHardLimit {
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
				traversedUrls,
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
					return responses, traversedUrls, errors.NewLLMError("Error while extracting useful urls", nil, err)
				}
			}
			if len(filteredUrls) == 0 {
				break
			}
		}
		scraped, err := ep.emitIncomingRequests(ctx, logger, filteredUrls, ev)
		if err != nil {
			logger.Errorw("Error while emitting requests", "error", err)
			return responses, traversedUrls, err
		}
		extracted := channels.Map(
			ctx,
			scraped,
			// NOTE(nrydanov): It's better to keep single-thread here as
			// task is simple
			1,
			func(r models.ExecutorResponse) models.ScrapeResponse {
				if len(r.Responses) == 0 {
					return models.ScrapeResponse{}
				}
				return r.Responses[0]
			},
		)
		parsedUrls = []string{}
		for r := range extracted {
			responses = append(responses, r)
			parsedUrls = append(
				parsedUrls,
				functools.Map(
					r.Parsed.Urls,
					func(u models.ScrapedURL) string {
						return u.FinalURL
					})...)
			traversedUrls[r.FinalUrl] = r
		}

		zap.S().Debugw(fmt.Sprintf("Saved %d responses", len(responses)))

	}

	return responses, traversedUrls, nil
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

	responses, traversedUrls, err := traversePage(ep, ctx, logger, ev, robots)
	if err != nil {
		return models.ExecutorResponse{
			Responses: responses,
			Error:     err,
		}
	}

	selectedUrls, err := ep.llmProcessor.ExtractUsefulUrls(
		ctx,
		ev.Request.LLMOptions.URLSelectionOptions.Prompt,
		ev.Request.LLMOptions.Model,
		ev.Request.LLMOptions.URLSelectionOptions.Schema,
		slices.Collect(maps.Keys(traversedUrls)),
	)
	if err != nil {
		logger.Errorw("Error while extracting useful urls", "error", err)
		return models.ExecutorResponse{
			Responses: responses,
			Error: errors.NewLLMError(
				"Error while extracting useful urls",
				nil,
				err,
			),
		}
	}

	// NOTE(nrydanov): It is expected that ExtractUsefulUrls call returns
	// URLs in order of ther importance
	selectedUrls = selectedUrls[:min(ev.Request.MaxUsefulUrls, len(selectedUrls))]

	selectedResponses := make([]models.ScrapeResponse, len(selectedUrls))
	for i, url := range selectedUrls {
		selectedResponses[i] = traversedUrls[url]
	}

	chunkResults, globalResult, err := processLLMTask(
		ctx,
		logger,
		ep,
		ev,
		selectedResponses,
	)

	return models.ExecutorResponse{
		Responses: responses,
		LLMResult: models.LLMResult{
			PageResults:   chunkResults,
			ReducedResult: globalResult,
		},
		Error: err,
	}
}
