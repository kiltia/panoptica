package eventprocessing

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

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

type chunk struct {
	FinalURL  string
	ChunkData string
}

type TraversedPages = map[urls.RawURL]models.ScrapeResponse

type ExecutionHandler func(
	ep *EventProcessor,
	logger *zap.SugaredLogger,
	ctx context.Context,
	cfg EventProcessorConfig,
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
		return nil, errors.New(
			errors.ErrorTypeUnexpected,
			"Unexpected execution mode",
		)
	}
}

// NOTE(nrydanov): This function should only be called on event with
// ExecutorRequest type inside as it does type assertion
func singleHandler(
	ep *EventProcessor,
	logger *zap.SugaredLogger,
	ctx context.Context,
	cfg EventProcessorConfig,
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
		return models.ExecutorResponse{Error: errors.New(
			errors.ErrorTypeComponent,
			"subscribing to response",
			errors.WithInner(err),
			errors.WithErrorCode(errors.ErrorCodePubsubError),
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

	if err := ep.scheduleScraperRequest(
		ctx,
		logger,
		scraperRequestEvent,
		request.EnableDomainLock,
	); err != nil {
		return models.ExecutorResponse{Error: err}
	}
	select {
	case <-ctx.Done():
		return models.ExecutorResponse{Error: errors.New(
			errors.ErrorTypeUnexpected,
			"response subscription expired",
			errors.WithErrorCode(errors.ErrorCodeExecutorTimeout),
		)}
	case resp := <-middlewareCh:
		logger.Debug("Handler got response from subscription")
		return resp
	}
}

// NOTE(nrydanov): This function should only be called on event with
// MapReduceExecutorRequest type inside as it does type assertion
func webVerificationHandler(
	ep *EventProcessor,
	logger *zap.SugaredLogger,
	ctx context.Context,
	cfg EventProcessorConfig,
	ev messaging.IncomingRequestEvent,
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

	strategy := NewWebVerificationStrategy(request.MaxUsefulUrls)
	traverser := NewPageTraverser(ep, logger, robots, strategy)

	config := TraversalConfig{
		Domain:           ev.Domain,
		Depth:            request.Depth,
		StableURLs:       request.StableURLs,
		URLHardLimit:     cfg.TaskExecutor.UrlsHardLimit,
		HeadlessStrategy: request.HeadlessStrategy,
		Request:          request,
		EnableDebug:      request.Debug,
	}

	result := traverser.TraversePages(ctx, config)

	return models.ExecutorResponse{
		Responses: convertTraversedPages(result.TraversedPages),
		Error:     result.Error,
		DebugInfo: result.DebugSteps,
	}
}

func llmHandler(
	ep *EventProcessor,
	logger *zap.SugaredLogger,
	ctx context.Context,
	cfg EventProcessorConfig,
	ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
) models.ExecutorResponse {
	request := ev.Request.(*models.LLMExecutorRequest)
	// Preconditions
	if !ep.llmProcessor.Available() {
		return models.ExecutorResponse{
			Error: errors.New(
				errors.ErrorTypeFeature,
				"LLM processor disabled at startup",
			),
		}
	}

	strategy := NewLLMStrategy(ep.llmProcessor, request, request.MaxUsefulUrls)
	traverser := NewPageTraverser(ep, logger, robots, strategy)

	config := TraversalConfig{
		Domain:           ev.Domain,
		Depth:            request.Depth,
		StableURLs:       request.StableURLs,
		URLHardLimit:     cfg.TaskExecutor.UrlsHardLimit,
		HeadlessStrategy: request.HeadlessStrategy,
		Request:          request,
		EnableDebug:      request.Debug,
	}

	traversalResult := traverser.TraversePages(ctx, config)
	if traversalResult.Error != nil {
		return models.ExecutorResponse{
			Responses: convertTraversedPages(traversalResult.TraversedPages),
			Error:     traversalResult.Error,
			DebugInfo: traversalResult.DebugSteps,
		}
	}

	traversedPages := traversalResult.TraversedPages
	steps := traversalResult.DebugSteps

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
		return models.ExecutorResponse{
			Responses: convertTraversedPages(traversedPages),
			Error:     err,
			DebugInfo: steps,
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
		ep,
		request,
		selected,
		cfg,
	)

	return models.ExecutorResponse{
		Responses: convertTraversedPages(traversedPages),
		ExecutionResult: models.Result{
			Results:       chunkResults,
			ReducedResult: globalResult,
		},
		Error:     err,
		DebugInfo: steps,
	}
}

func llmProcessingStep(
	ctx context.Context,
	ep *EventProcessor,
	request *models.LLMExecutorRequest,
	responses []models.ScrapeResponse,
	cfg EventProcessorConfig,
) ([]models.TaskResult, models.TaskResult, error) {
	// Early validation
	if len(responses) == 0 {
		return nil, models.TaskResult{
			Error: errors.New(
				errors.ErrorTypeBadRequest,
				"no responses to process",
			),
		}, nil
	}

	// Create chunks based on grouping strategy
	var chunks <-chan chunk
	switch request.LLMOptions.GroupingStrategy {
	case models.GroupingStrategyPage:
		chunks = channels.Map(
			ctx,
			channels.Stream(ctx, responses),
			cfg.Worker.TaskParallelism,
			func(r models.ScrapeResponse) chunk {
				return chunk{
					FinalURL:  r.FinalUrl,
					ChunkData: r.Parsed.FullText,
				}
			},
		)
	case models.GroupingStrategyChunk:
		chunks = createTextChunks(responses, request.LLMOptions.ChunkSize)
	}

	// Process chunks through LLM
	processed := channels.Map(
		ctx,
		chunks,
		cfg.Worker.TaskParallelism,
		func(chunk chunk) models.TaskResult {
			return processChunk(ctx, ep, request, chunk)
		},
	)

	// Collect results
	var results []models.TaskResult
	for r := range processed {
		results = append(results, r)
	}

	if len(results) == 0 {
		return nil, models.TaskResult{
			Error: errors.New(
				errors.ErrorTypeComponent,
				"no results produced from chunks",
			),
		}, nil
	}

	// Combine results for final analysis
	finalResult, err := combineResults(ctx, ep, request, results)
	return results, finalResult, err
}

// createTextChunks creates a stream of text chunks from responses
func createTextChunks(
	responses []models.ScrapeResponse,
	chunkSize int,
) <-chan chunk {
	out := make(chan chunk)
	go func() {
		defer close(out)
		for _, r := range responses {
			text := r.Parsed.FullText
			if len(text) == 0 {
				continue
			}

			// Create chunks without creating duplicate last chunk
			for i := 0; i < len(text); i += chunkSize {
				end := min(i+chunkSize, len(text))
				chunkData := text[i:end]

				if strings.TrimSpace(chunkData) != "" {
					out <- chunk{
						FinalURL:  r.FinalUrl,
						ChunkData: chunkData,
					}
				}
			}
		}
	}()
	return out
}

// processChunk processes a single chunk through LLM
func processChunk(
	ctx context.Context,
	ep *EventProcessor,
	request *models.LLMExecutorRequest,
	chunk chunk,
) models.TaskResult {
	if strings.TrimSpace(chunk.ChunkData) == "" {
		return models.TaskResult{
			SourceURL: chunk.FinalURL,
			Error: errors.New(
				errors.ErrorTypeBadRequest,
				"chunk content is empty",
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
		return models.TaskResult{
			SourceURL: chunk.FinalURL,
			Error:     fmt.Errorf("LLM processing failed: %w", err),
		}
	}

	return models.TaskResult{
		SourceURL: chunk.FinalURL,
		Result:    resp,
	}
}

// combineResults combines individual chunk results into final analysis
func combineResults(
	ctx context.Context,
	ep *EventProcessor,
	request *models.LLMExecutorRequest,
	results []models.TaskResult,
) (models.TaskResult, error) {
	// Filter out results with errors
	var validResults []models.TaskResult
	for _, r := range results {
		if r.Error == nil && len(r.Result) > 0 {
			validResults = append(validResults, r)
		}
	}

	if len(validResults) == 0 {
		return models.TaskResult{
			Error: errors.New(
				errors.ErrorTypeComponent,
				"no valid results for final analysis",
			),
		}, nil
	}

	// Combine results with better separator
	combinedContent := strings.Join(
		functools.Map(validResults, func(r models.TaskResult) string {
			return string(r.Result)
		}),
		"\n---\n",
	)

	analysis, _, err := ep.llmProcessor.Process(
		ctx,
		request.LLMOptions.ResultProcessingOptions.Prompt,
		request.LLMOptions.Model,
		request.LLMOptions.ResultProcessingOptions.Config,
		combinedContent,
	)
	if err != nil {
		return models.TaskResult{
			Error: fmt.Errorf("final analysis failed: %w", err),
		}, nil
	}

	return models.TaskResult{Result: analysis}, nil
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
