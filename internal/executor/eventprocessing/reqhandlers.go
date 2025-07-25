package eventprocessing

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"crawler/internal/executor/config"
	"crawler/internal/executor/messaging"
	s "crawler/internal/executor/state"
	"crawler/pkg/errors"
	"crawler/pkg/headers"
	"crawler/pkg/models"
	"crawler/pkg/urls"
	"crawler/pkg/util/channels"
	"crawler/pkg/util/functools"

	"github.com/temoto/robotstxt"
	"go.uber.org/zap"
)

type TraversedPages = map[urls.RawURL]models.ScrapeResponse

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

// NOTE(nrydanov): This function should only be called on event with
// ExecutorRequest type inside as it does type assertion
func singleHandler(
	ep *EventProcessor,
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
) models.ExecutorResponse {
	var err error
	request := ev.Request.(*models.ExecutorRequest)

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
			middlewareCh <- models.ExecutorResponse{Error: err}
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

	scraperRequestEvent := messaging.ScraperRequestEvent{
		RequestID: ev.RequestID,
		Domain:    ev.Domain,
	}

	if request.EnableCrawlDelay {
		scraperRequestEvent.SimpleWait = robots.FindGroup(
			headers.SimpleUserAgent,
		).CrawlDelay
		scraperRequestEvent.HeadlessWait = robots.FindGroup(
			headers.HeadlessUserAgent,
		).CrawlDelay
	}

	if err := ep.emitScraperRequest(
		ctx,
		logger,
		scraperRequestEvent,
		request.EnableDomainLock,
	); err != nil {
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

// NOTE(nrydanov): This function should only be called on event with
// MapReduceExecutorRequest type inside as it does type assertion
func webVerificationHandler(
	ep *EventProcessor, logger *zap.SugaredLogger,
	ctx context.Context, ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
) models.ExecutorResponse {
	request := ev.Request.(*models.WebVerificationRequest)
	logger.Debugw(
		"Handling web verification request",
		"depth",
		request.Depth,
		"max_useful_urls",
		request.MaxUsefulUrls,
	)
	foundURLs := map[urls.RawURL]urls.ScrapedURL{
		ev.Domain: {URL: ev.Domain},
	}
	traversedPages := make(TraversedPages)
	filter := NewScraperFilter(
		robots,
		request.HeadlessStrategy,
		logger,
	)
	steps := make([]*models.DebugStep, request.Depth)
	for d := range request.Depth {
		foundSlice := slices.Collect(maps.Keys(foundURLs))
		steps[d] = &models.DebugStep{AvailableURLs: foundSlice}
		logger.
			Debugw(
				"Started new stage of scraping",
				"n_responses",
				len(traversedPages),
			)
		filter.Add(foundSlice)
		var filteredURLs []urls.ScrapedURL
		if d == 0 {
			for _, u := range foundURLs {
				filteredURLs = append(filteredURLs, u)
			}
		} else {
			var err error
			filteredURLs, err = filter.Filter(
				steps[d],
				slices.Collect(maps.Values(foundURLs)),
				traversedPages,
			)
			steps[d].AddPrefilteredURLs(filteredURLs)
			if err != nil {
				logger.Errorw("Error while filtering URLs", "error", err)
				return models.ExecutorResponse{
					Responses: convertTraversedPages(traversedPages),
					Error: errors.NewUnexpectedError(
						"Error while filtering URLs",
						nil,
						err,
					),
				}
			}
		}
		filteredURLs = urls.GetPriorityLinks(
			filteredURLs,
			request.MaxUsefulUrls,
		)
		steps[d].AddSelectedURLs(filteredURLs)

		if len(filteredURLs) == 0 {
			break
		}
		zap.S().
			Debugw("Extracted useful urls", "count", len(filteredURLs), "urls", filteredURLs)

		scraped, err := ep.emitIncomingRequests(
			ctx,
			logger,
			filteredURLs,
			ev.Request.(models.MapReduceRequest),
			ev.Domain,
		)
		if err != nil {
			logger.Errorw("Error while emitting requests", "error", err)
			return models.ExecutorResponse{
				Responses: convertTraversedPages(traversedPages),
				Error:     err,
			}
		}

		foundURLs = map[urls.RawURL]urls.ScrapedURL{}
		for resp := range scraped {
			if resp.Error != nil {
				return models.ExecutorResponse{
					Responses: convertTraversedPages(traversedPages),
					Error:     resp.Error,
				}
			}
			if len(resp.Responses) == 0 {
				return models.ExecutorResponse{
					Responses: convertTraversedPages(traversedPages),
					Error: errors.NewUnexpectedError(
						"No responses from Scraper with empty error",
						nil,
					),
				}
			}
			r := resp.Responses[0]
			if d == 0 {
				r.MainPage = true
			}
			traversedPages[r.FinalUrl] = r
			if d == 0 {
				mainPage, parseErr := urls.ParseRawURL(r.FinalUrl)
				if parseErr != nil {
					return models.ExecutorResponse{
						Responses: convertTraversedPages(traversedPages),
						Error: errors.NewUnexpectedError(
							"Error while parsing main page URL",
							nil,
							parseErr,
						),
					}
				}
				if r.Error != nil {
					return models.ExecutorResponse{
						Responses: convertTraversedPages(traversedPages),
					}
				}
				filter.SetMainPageURL(mainPage)
			}
			for _, u := range r.Parsed.Urls {
				foundURLs[u.FinalURL()] = u
			}
		}
	}

	return models.ExecutorResponse{
		Responses: convertTraversedPages(traversedPages),
		ExecutionResult: models.Result{
			DebugInfo: steps,
		},
	}
}

func llmHandler(
	ep *EventProcessor,
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
) models.ExecutorResponse {
	request := ev.Request.(*models.LLMExecutorRequest)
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

	traversedPages, steps, err := traversePagesWithLLM(
		ep,
		ctx,
		logger,
		request,
		robots,
		ev.Domain,
	)
	if err != nil {
		return models.ExecutorResponse{
			Responses: convertTraversedPages(traversedPages),
			ExecutionResult: models.Result{
				DebugInfo: steps,
			},
			Error: err,
		}
	}

	logger.Debugw(
		"Selecting between the following URLs",
		"urls",
		slices.Collect(maps.Keys(traversedPages)),
	)

	successPageURLs := make([]string, 0)
	for u, r := range traversedPages {
		if r.Error == nil {
			if r.FinalUrl != "" {
				successPageURLs = append(successPageURLs, u)
			} else {
				logger.Warnw("Final URL is empty for response with empty error so it will be skipped", "response", r)
			}
		}
	}

	selectedUrls, _, err := ep.llmProcessor.ExtractUsefulUrls(
		ctx,
		request.LLMOptions.URLSelectionOptions.Prompt,
		request.LLMOptions.Model,
		request.LLMOptions.URLSelectionOptions.Config,
		functools.Map(successPageURLs, func(u string) urls.ScrapedURL {
			return urls.ScrapedURL{URL: u}
		}),
	)
	zap.S().Debugw("Extracted useful urls", "urls", selectedUrls)
	if err != nil {
		logger.Errorw("Error while extracting useful urls", "error", err)
		return models.ExecutorResponse{
			Responses: convertTraversedPages(traversedPages),
			Error: errors.NewLLMError(
				"Error while extracting useful urls",
				nil,
				err,
			),
			ExecutionResult: models.Result{
				DebugInfo: steps,
			},
		}
	}

	// NOTE(nrydanov): It is expected that ExtractUsefulUrls call returns
	// URLs in order of ther importance
	selectedUrls = selectedUrls[:min(request.MaxUsefulUrls, len(selectedUrls))]

	selected := make([]models.ScrapeResponse, 0)
	for _, url := range selectedUrls {
		selected = append(selected, traversedPages[url.FinalURL()])
	}

	chunkResults, globalResult, err := llmProcessingStep(
		ctx,
		logger,
		ep,
		request,
		selected,
	)

	return models.ExecutorResponse{
		Responses: convertTraversedPages(traversedPages),
		ExecutionResult: models.Result{
			Results:       chunkResults,
			ReducedResult: globalResult,
			DebugInfo:     steps,
		},
		Error: err,
	}
}

func llmProcessingStep(
	ctx context.Context,
	logger *zap.SugaredLogger,
	ep *EventProcessor,
	request *models.LLMExecutorRequest,
	responses []models.ScrapeResponse,
) ([]models.TaskResult, models.TaskResult, error) {
	type chunk struct {
		FinalURL  string
		ChunkData string
	}
	var chunks <-chan chunk
	switch request.LLMOptions.GroupingStrategy {
	case models.GroupingStrategyPage:
		chunks = channels.Map(
			ctx,
			channels.Stream(ctx, responses),
			config.C.Executor.TaskParallelism,
			func(r models.ScrapeResponse) chunk {
				return chunk{
					FinalURL:  r.FinalUrl,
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
				for _, r := range responses {
					completeParts := len(r.Parsed.FullText) / chunkSize
					for i := 0; i < len(r.Parsed.FullText); i += chunkSize {
						chunkData := string(
							r.Parsed.FullText[i:min(i+chunkSize, len(r.Parsed.FullText))],
						)
						out <- chunk{FinalURL: r.FinalUrl, ChunkData: chunkData}
					}
					lastChunk := string(
						r.Parsed.FullText[completeParts*chunkSize:],
					)
					out <- chunk{FinalURL: r.FinalUrl, ChunkData: lastChunk}
				}
			}()
			return out
		}
		chunks = createChunkStream(responses, request.LLMOptions.ChunkSize)

	}
	mapper := func(chunk chunk) models.TaskResult {
		if chunk.ChunkData == "" {
			return models.TaskResult{
				SourceURL: chunk.FinalURL,
				Error: errors.NewLLMError(
					"LLM task failed, got empty response",
					nil,
				),
			}
		}
		resp, _, err := ep.llmProcessor.Process(
			ctx,
			request.LLMOptions.PageProcessingOptions.Prompt,
			request.LLMOptions.Model,
			request.LLMOptions.PageProcessingOptions.Config,
			chunk.ChunkData,
		)
		if err != nil {
			logger.Errorw("Error while processing page", "error", err)
			return models.TaskResult{
				SourceURL: chunk.FinalURL,
				Error: errors.NewLLMError(
					"Failed to process page",
					nil,
					err,
				),
			}
		} else {
			return models.TaskResult{SourceURL: chunk.FinalURL, Result: resp}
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
	analysis, _, err := ep.llmProcessor.Process(
		ctx,
		request.LLMOptions.ResultProcessingOptions.Prompt,
		request.LLMOptions.Model,
		request.LLMOptions.ResultProcessingOptions.Config,
		strings.Join(
			functools.Map(results, func(r models.TaskResult) string {
				return string(r.Result)
			}),
			"\n",
		),
	)
	if err != nil {
		zap.S().Errorw("Error while processing LLM results", "error", err)
		return results, models.TaskResult{Error: errors.NewLLMError(
			"Error while processing LLM results",
			nil,
			err,
		)}, nil
	} else {
		return results, models.TaskResult{Result: analysis}, err
	}
}

func traversePagesWithLLM(
	ep *EventProcessor,
	ctx context.Context,
	logger *zap.SugaredLogger,
	request *models.LLMExecutorRequest,
	robots *robotstxt.RobotsData,
	domain string,
) (TraversedPages, []*models.DebugStep, error) {
	logger.Debugw("Started traversing page")
	foundURLs := map[urls.RawURL]urls.ScrapedURL{
		request.URL: {Original: request.URL},
	}
	traversedPages := make(TraversedPages)
	steps := make([]*models.DebugStep, request.Depth)
	filter := NewScraperFilter(
		robots,
		request.HeadlessStrategy,
		logger,
	)
	for d := range request.Depth {
		foundSlice := slices.Collect(maps.Keys(foundURLs))
		steps[d] = &models.DebugStep{AvailableURLs: foundSlice}
		var filteredUrls []urls.ScrapedURL
		filter.Add(foundSlice)
		// NOTE(nrydanov): If there are no responses, we should not filter
		if d == 0 {
			logger.Debugw("First stage of scraping, filtering won't be applied")
			for _, u := range foundURLs {
				filteredUrls = append(filteredUrls, u)
			}
		} else {
			var err error
			logger.Debugw("Performing base URL filtering")
			// NOTE(nrydanov): This check is required to reduce context length
			// for the model for costs and quality purposes
			filteredUrls, err = filter.Filter(
				steps[d],
				slices.Collect(maps.Values(foundURLs)),
				traversedPages,
			)
			if err != nil {
				logger.Errorw("Error while filtering URLs", "error", err)
				return traversedPages, steps, errors.NewUnexpectedError(
					"Error while filtering URLs",
					nil,
					err,
				)
			}
			if config.C.Executor.StableUsefulUrls {
				slices.SortFunc(filteredUrls, func(a, b urls.ScrapedURL) int {
					return -strings.Compare(a.FinalURL(), b.FinalURL())
				})
			}
			steps[d].AddPrefilteredURLs(filteredUrls)
			// NOTE(nrydanov): This condition is required to avoid request
			// without candidates
			if len(filteredUrls) != 0 {
				var prompt string
				var err error
				logger.Debugw("Performing LLM URL selection")
				filteredUrls, prompt, err = ep.llmProcessor.ExtractUsefulUrls(
					ctx,
					request.LLMOptions.URLSelectionOptions.Prompt,
					request.LLMOptions.Model,
					request.LLMOptions.URLSelectionOptions.Config,
					filteredUrls,
				)
				steps[d].AddLLMData(filteredUrls, prompt)
				if err != nil {
					logger.Errorw("Error while extracting useful urls", "error", err)
					return traversedPages, steps, errors.NewLLMError("Error while extracting useful urls", nil, err)
				}
			}
			// NOTE(nrydanov): This is double-check to ensure LLM didn't added
			// any unexpected URLs
			logger.Debugw("Performing post-LLM URL filtering")
			filteredUrls, err = filter.Filter(
				steps[d],
				filteredUrls,
				traversedPages,
			)
			if err != nil {
				logger.Errorw("Error while filtering URLs", "error", err)
				return traversedPages, steps, errors.NewUnexpectedError(
					"Error while filtering URLs",
					nil,
					err,
				)
			}
			filteredUrls = filteredUrls[:min(config.C.Executor.UrlsHardLimit, len(filteredUrls))]
			// NOTE(nrydanov): If there are no more URLs to process or
			// we've reached hard limit we'll break the loop here
			if len(filteredUrls) == 0 {
				break
			}

			steps[d].AddSelectedURLs(filteredUrls)
		}
		scraped, err := ep.emitIncomingRequests(
			ctx,
			logger,
			filteredUrls,
			request,
			domain,
		)
		if err != nil {
			logger.Errorw("Error while emitting requests", "error", err)
			return traversedPages, steps, err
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
		foundURLs = map[string]urls.ScrapedURL{}
		for r := range extracted {
			for _, u := range r.Parsed.Urls {
				foundURLs[u.FinalURL()] = u
			}
			if d == 0 {
				if r.Error != nil {
					return traversedPages, steps, nil
				}

				mainPage, parseErr := urls.ParseRawURL(r.FinalUrl)
				if parseErr != nil {
					return traversedPages, steps, errors.NewUnexpectedError(
						"Error while parsing main page URL",
						nil,
						parseErr,
					)
				}
				filter.SetMainPageURL(mainPage)
				r.MainPage = true
			}
			traversedPages[r.FinalUrl] = r
		}

		zap.S().Debugw(fmt.Sprintf("Saved %d responses", len(traversedPages)))

	}

	return traversedPages, steps, nil
}

func convertTraversedPages(
	traversedPages TraversedPages,
) []models.ScrapeResponse {
	var responses []models.ScrapeResponse
	for _, r := range traversedPages {
		responses = append(responses, r)
	}
	slices.SortFunc(responses, func(a, b models.ScrapeResponse) int {
		if a.MainPage {
			return -1
		} else if b.MainPage {
			return 1
		}
		return 0
	})
	return responses
}
