package eventprocessing

import (
	"context"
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

	parsedUrls := []urls.ScrapedURL{{URL: ev.Domain}}

	processedUrls := make(map[string]struct{})
	var responses []models.ScrapeResponse
	for {
		zap.S().
			Debugw("Started new stage of scraping", "n_responses", len(responses))
		var filteredUrls []urls.ScrapedURL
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
			func(url urls.ScrapedURL) bool {
				ok, err := checkRobotsTxt(
					logger,
					*robots,
					url.URL,
					ev.Request.HeadlessStrategy,
				)
				return ok && err == nil
			},
		)
		zap.S().
			Debugw("The number of URLs after checking robots.txt restrictions", "count", len(filteredUrls))
		filteredUrls = functools.Filter(
			filteredUrls,
			func(url urls.ScrapedURL) bool {
				_, ok := processedUrls[url.URL]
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
			slices.SortFunc(filteredUrls, func(a, b urls.ScrapedURL) int {
				return len(a.URL) - len(b.URL)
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
		scraped, err := ep.emitIncomingRequests(ctx, logger, filteredUrls, ev)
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

		parsedUrls = []urls.ScrapedURL{}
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

func performURLSelection(
	logger *zap.SugaredLogger,
	ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
	traversed TraversedPages,
	stepInfo *models.Step,
	mainPageURL *url.URL,
	candidates []urls.ScrapedURL,
) []urls.ScrapedURL {
	// NOTE(nrydanov): It is okay to perform this check even if we passed
	// parse_rebots_txt=false, because robots is empty in this case.
	filteredUrls := functools.Filter(
		candidates,
		func(cand urls.ScrapedURL) bool {
			finalURL := cand.FinalURL()
			// NOTE(nrydanov): This removing bad extensions, links outside the domain
			// and other stuff
			{
				useful := urls.IsUseful(cand, *mainPageURL)
				if !useful {
					stepInfo.FilteredAsUseless = append(
						stepInfo.FilteredAsUseless,
						finalURL,
					)
					return false
				}
			}
			// NOTE(nrydanov): Robots.txt check
			{
				robotsOk, err := checkRobotsTxt(
					logger,
					*robots,
					cand.FinalURL(),
					ev.Request.HeadlessStrategy,
				)
				robotsOk = robotsOk && err == nil
				if !robotsOk {
					stepInfo.FilteredByRobots = append(
						stepInfo.FilteredByRobots,
						cand.FinalURL(),
					)
					return false
				}
			}
			// NOTE(nrydanov): Remove already processed URLs
			{
				_, exists := traversed[cand.FinalURL()]
				if exists {
					stepInfo.FilteredAsTraversed = append(
						stepInfo.FilteredAsTraversed,
						cand.FinalURL(),
					)
					return false
				}
			}
			// NOTE(nrydanov): Filter out URLs that can't be parsed and empty URLS
			_, err := url.Parse(finalURL)
			ok := err == nil && finalURL != ""
			if !ok {
				stepInfo.FilteredAsNotParsed = append(
					stepInfo.FilteredAsNotParsed,
					finalURL,
				)
				return false
			}
			return true
		},
	)
	// NOTE(nrydanov): Filter out already processed URLs
	filteredUrls = functools.Filter(
		filteredUrls,
		func(url urls.ScrapedURL) bool {
			_, exists := traversed[url.FinalURL()]
			if exists {
				stepInfo.FilteredAsTraversed = append(
					stepInfo.FilteredAsTraversed,
					url.FinalURL(),
				)
			}
			return !exists
		},
	)

	// NOTE(nrydanov): This removing bad extensions, links outside the domain
	// and other stuff
	filteredUrls = functools.Filter(
		filteredUrls,
		func(cand urls.ScrapedURL) bool {
			finalURL := cand.FinalURL()
			useful := urls.IsUseful(cand, *mainPageURL)
			if !useful {
				stepInfo.FilteredAsUseless = append(
					stepInfo.FilteredAsUseless,
					finalURL,
				)
			}
			return useful
		},
	)

	// NOTE(nrydanov): Filter out URLs that can't be parsed and empty URLS
	filteredUrls = functools.Filter(
		filteredUrls,
		func(cand urls.ScrapedURL) bool {
			finalURL := cand.FinalURL()
			_, err := url.Parse(finalURL)
			ok := err == nil && finalURL != ""
			if !ok {
				stepInfo.FilteredAsNotParsed = append(
					stepInfo.FilteredAsNotParsed,
					finalURL,
				)
			}
			return ok
		},
	)

	zap.S().
		Debugw("Filtered URLs", "count", len(filteredUrls), "urls", filteredUrls)

	return filteredUrls
}

func llmProcessingStep(
	ctx context.Context,
	logger *zap.SugaredLogger,
	ep *EventProcessor,
	ev messaging.IncomingRequestEvent,
	responses []models.ScrapeResponse,
) ([]models.TaskResult, models.TaskResult, error) {
	type chunk struct {
		FinalURL  string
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
		chunks = createChunkStream(responses, ev.Request.LLMOptions.ChunkSize)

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
		resp, err := ep.llmProcessor.Process(
			ctx,
			ev.Request.LLMOptions.PageProcessingOptions.Prompt,
			ev.Request.LLMOptions.Model,
			ev.Request.LLMOptions.PageProcessingOptions.Schema,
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
		return results, models.TaskResult{Error: errors.NewLLMError(
			"Error while processing LLM results",
			nil,
			err,
		)}, nil
	} else {
		return results, models.TaskResult{Result: analysis}, err
	}
}

type TraversedPages = map[string]models.ScrapeResponse

func traversePages(
	ep *EventProcessor,
	ctx context.Context,
	logger *zap.SugaredLogger,
	ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
) (TraversedPages, []*models.Step, error) {
	logger.Debugw("Started traversing page")
	scrapedUrls := map[string]urls.ScrapedURL{
		ev.Request.URL: {Original: ev.Request.URL},
	}
	traversedPages := make(TraversedPages)
	var err error
	var mainPageUrl *url.URL
	steps := make([]*models.Step, ev.Request.Depth)
	for d := range ev.Request.Depth {
		scrapedSlice := slices.Collect(maps.Values(scrapedUrls))
		stepInfo := models.Step{AvailableURLs: functools.Map(
			scrapedSlice,
			func(u urls.ScrapedURL) string { return u.FinalURL() },
		)}
		nResponses := len(traversedPages)
		zap.S().
			Debugw(
				"Started new stage of scraping",
				"n_responses",
				nResponses,
				"depth",
				d,
			)
		var filteredUrls []urls.ScrapedURL
		// NOTE(nrydanov): If there are no responses, we should not filter
		if nResponses == 0 {
			filteredUrls = scrapedSlice
		} else {
			// NOTE(nrydanov): This check is required to reduce context length
			// for the model for costs and quality purposes
			filteredUrls = performURLSelection(
				logger,
				ev,
				robots,
				traversedPages,
				&stepInfo,
				mainPageUrl,
				scrapedSlice,
			)
			if config.C.Executor.StableUsefulUrls {
				slices.SortFunc(filteredUrls, func(a, b urls.ScrapedURL) int {
					return strings.Compare(a.FinalURL(), b.FinalURL())
				})
			}
			stepInfo.PrefilteredURLs = functools.Map(
				filteredUrls,
				func(u urls.ScrapedURL) string { return u.FinalURL() },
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
				stepInfo.SuggestedURLs = functools.Map(
					filteredUrls,
					func(u urls.ScrapedURL) string { return u.FinalURL() },
				)
				if err != nil {
					logger.Errorw("Error while extracting useful urls", "error", err)
					return traversedPages, steps, errors.NewLLMError("Error while extracting useful urls", nil, err)
				}
			}
			// NOTE(nrydanov): This is double-check to ensure LLM didn't added
			// any unexpected URLs
			filteredUrls = performURLSelection(
				logger,
				ev,
				robots,
				traversedPages,
				&stepInfo,
				mainPageUrl,
				filteredUrls,
			)
			filteredUrls = filteredUrls[:min(config.C.Executor.UrlsHardLimit, len(filteredUrls))]
			// NOTE(nrydanov): If there are no more URLs to process or
			// we've reached hard limit we'll break the loop here
			if len(filteredUrls) == 0 {
				steps[d] = &stepInfo
				break
			}

			stepInfo.SelectedURLs = functools.Map(
				filteredUrls,
				func(u urls.ScrapedURL) string { return u.FinalURL() },
			)
		}
		scraped, err := ep.emitIncomingRequests(ctx, logger, filteredUrls, ev)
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
		scrapedUrls = map[string]urls.ScrapedURL{}
		for r := range extracted {
			for _, u := range r.Parsed.Urls {
				scrapedUrls[u.FinalURL()] = u
			}
			traversedPages[r.FinalUrl] = r
			if mainPageUrl == nil {
				mainPageUrl, err = urls.ParseRawURL(r.FinalUrl)
				if err != nil {
					return traversedPages, steps, err
				}
			}
		}

		zap.S().Debugw(fmt.Sprintf("Saved %d responses", len(traversedPages)))
		steps[d] = &stepInfo

	}

	return traversedPages, steps, nil
}

func llmHandler(
	ep *EventProcessor,
	logger *zap.SugaredLogger,
	ctx context.Context,
	ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
) models.ExecutorResponse {
	convertTraversedPages := func(traversedPages TraversedPages) []models.ScrapeResponse {
		var responses []models.ScrapeResponse
		for _, r := range traversedPages {
			responses = append(responses, r)
		}
		return responses
	}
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

	traversedPages, steps, err := traversePages(ep, ctx, logger, ev, robots)
	if err != nil {
		return models.ExecutorResponse{
			Responses: convertTraversedPages(traversedPages),
			LLMResult: models.LLMResult{
				Steps: steps,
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

	selectedUrls, err := ep.llmProcessor.ExtractUsefulUrls(
		ctx,
		ev.Request.LLMOptions.URLSelectionOptions.Prompt,
		ev.Request.LLMOptions.Model,
		ev.Request.LLMOptions.URLSelectionOptions.Schema,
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
			LLMResult: models.LLMResult{
				Steps: steps,
			},
		}
	}

	// NOTE(nrydanov): It is expected that ExtractUsefulUrls call returns
	// URLs in order of ther importance
	selectedUrls = selectedUrls[:min(ev.Request.MaxUsefulUrls, len(selectedUrls))]

	selected := make([]models.ScrapeResponse, 0)
	for _, url := range selectedUrls {
		selected = append(selected, traversedPages[url.FinalURL()])
	}

	chunkResults, globalResult, err := llmProcessingStep(
		ctx,
		logger,
		ep,
		ev,
		selected,
	)

	return models.ExecutorResponse{
		Responses: convertTraversedPages(traversedPages),
		LLMResult: models.LLMResult{
			Results:       chunkResults,
			ReducedResult: globalResult,
			Steps:         steps,
		},
		Error: err,
	}
}
