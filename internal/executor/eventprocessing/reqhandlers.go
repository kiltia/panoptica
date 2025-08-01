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
	"crawler/pkg/log"
	"crawler/pkg/models"
	"crawler/pkg/urls"
	"crawler/pkg/util/channels"
	"crawler/pkg/util/functools"

	"github.com/temoto/robotstxt"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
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
		// Use background context for logging since we don't have a span context here
		log.S(context.Background()).
			Warnw("Unexpected execution mode", "mode", mode)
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
	tracer := otel.Tracer("executor.handlers")
	ctx, span := tracer.Start(ctx, "singleHandler",
		trace.WithAttributes(
			attribute.String("request_id", ev.RequestID.String()),
			attribute.String("url", ev.Request.GetBaseRequest().URL),
		),
	)
	defer span.End()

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

	ctx2, scheduleSpan := tracer.Start(ctx, "scheduleScraperRequest")
	if err := ep.scheduleScraperRequest(
		ctx2,
		logger,
		scraperRequestEvent,
		request.EnableDomainLock,
	); err != nil {
		scheduleSpan.RecordError(err)
		scheduleSpan.End()
		span.RecordError(err)
		return models.ExecutorResponse{Error: err}
	}
	scheduleSpan.End()
	select {
	case <-ctx.Done():
		err := errors.New(
			errors.ErrorTypeUnexpected,
			"response subscription expired",
			errors.WithErrorCode(errors.ErrorCodeExecutorTimeout),
		)
		span.RecordError(err)
		return models.ExecutorResponse{Error: err}
	case resp := <-middlewareCh:
		log.S(ctx).With(
			"request_id", ev.RequestID.String(),
			"url", request.URL,
		).Debug("Handler got response from subscription")
		if resp.Error != nil {
			span.RecordError(resp.Error)
		}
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
	tracer := otel.Tracer("executor.handlers")
	ctx, span := tracer.Start(ctx, "webVerificationHandler",
		trace.WithAttributes(
			attribute.String("request_id", ev.RequestID.String()),
			attribute.String("url", ev.Request.GetBaseRequest().URL),
		),
	)
	defer span.End()

	request := ev.Request.(*models.WebVerificationRequest)
	log.S(ctx).With(
		"request_id", ev.RequestID.String(),
		"url", request.URL,
	).Debugw(
		"Handling web verification request",
		"depth",
		request.Depth,
		"max_useful_urls",
		request.MaxUsefulUrls,
	)

	span.SetAttributes(
		attribute.Int("depth", request.Depth),
		attribute.Int("max_useful_urls", request.MaxUsefulUrls),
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

	if result.Error != nil {
		span.RecordError(result.Error)
	}
	span.SetAttributes(
		attribute.Int("traversed_pages_count", len(result.TraversedPages)),
	)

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
	tracer := otel.Tracer("executor.handlers")
	ctx, span := tracer.Start(ctx, "llmHandler",
		trace.WithAttributes(
			attribute.String("request_id", ev.RequestID.String()),
			attribute.String("url", ev.Request.GetBaseRequest().URL),
		),
	)
	defer span.End()

	request := ev.Request.(*models.LLMExecutorRequest)
	// Preconditions
	if !ep.llmProcessor.Available() {
		err := errors.New(
			errors.ErrorTypeFeature,
			"LLM processor disabled at startup",
		)
		span.RecordError(err)
		return models.ExecutorResponse{
			Error: err,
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
		span.RecordError(traversalResult.Error)
		return models.ExecutorResponse{
			Responses: convertTraversedPages(traversalResult.TraversedPages),
			Error:     traversalResult.Error,
			DebugInfo: traversalResult.DebugSteps,
		}
	}
	span.SetAttributes(
		attribute.Int(
			"traversed_pages_count",
			len(traversalResult.TraversedPages),
		),
	)

	traversedPages := traversalResult.TraversedPages
	steps := traversalResult.DebugSteps

	log.S(ctx).With(
		"request_id", ev.RequestID.String(),
	).Debugw(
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
				log.S(ctx).With(
					"request_id", ev.RequestID.String(),
				).Warnw("Final URL is empty for response with empty error so it will be skipped", "response", r)
			}
		}
	}

	ctx2, urlSelectionSpan := tracer.Start(ctx, "llmHandler.extractUsefulUrls")
	selectedUrls, _, err := ep.llmProcessor.ExtractUsefulUrls(
		ctx2,
		request.URLSelectionOptions.Prompt,
		request.Model,
		request.URLSelectionOptions.Config,
		functools.Map(successPageURLs, func(u string) urls.ScrapedURL {
			return urls.ScrapedURL{ResolvedURL: u}
		}),
	)
	urlSelectionSpan.SetAttributes(
		attribute.Int("selected_urls_count", len(selectedUrls)),
	)
	log.S(ctx).With(
		"request_id", ev.RequestID.String(),
	).Debugw("Extracted useful urls", "urls", selectedUrls)
	if err != nil {
		urlSelectionSpan.RecordError(err)
		urlSelectionSpan.End()
		span.RecordError(err)
		return models.ExecutorResponse{
			Responses: convertTraversedPages(traversedPages),
			Error:     err,
			DebugInfo: steps,
		}
	}
	urlSelectionSpan.End()

	// NOTE(nrydanov): It is expected that ExtractUsefulUrls call returns
	// URLs in order of ther importance
	selectedUrls = selectedUrls[:min(request.MaxUsefulUrls, len(selectedUrls))]

	selected := make([]models.ScrapeResponse, 0)
	for _, url := range selectedUrls {
		selected = append(selected, traversedPages[url.ResolvedURL])
	}

	chunkResults, globalResult, err := llmProcessingStep(
		ctx,
		ep,
		request,
		selected,
		cfg,
	)
	if err != nil {
		span.RecordError(err)
	}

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
	tracer := otel.Tracer("executor.llm")
	ctx, span := tracer.Start(ctx, "llmProcessingStep",
		trace.WithAttributes(
			attribute.Int("responses_count", len(responses)),
			attribute.String(
				"grouping_strategy",
				string(request.GroupingStrategy),
			),
			attribute.String("model", request.Model),
		),
	)
	defer span.End()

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
	switch request.GroupingStrategy {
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
		chunks = createTextChunks(responses, request.ChunkSize)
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

	span.SetAttributes(attribute.Int("chunks_processed", len(results)))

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
	if err != nil {
		span.RecordError(err)
	}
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
	tracer := otel.Tracer("executor.llm")
	ctx, span := tracer.Start(ctx, "processChunk",
		trace.WithAttributes(
			attribute.String("source_url", chunk.FinalURL),
			attribute.Int("chunk_size", len(chunk.ChunkData)),
		),
	)
	defer span.End()

	if strings.TrimSpace(chunk.ChunkData) == "" {
		err := errors.New(
			errors.ErrorTypeBadRequest,
			"chunk content is empty",
		)
		span.RecordError(err)
		return models.TaskResult{
			SourceURL: chunk.FinalURL,
			Error:     err,
		}
	}

	resp, _, err := ep.llmProcessor.Process(
		ctx,
		request.PageProcessingOptions.Prompt,
		request.Model,
		request.PageProcessingOptions.Config,
		chunk.ChunkData,
	)
	if err != nil {
		span.RecordError(err)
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
	tracer := otel.Tracer("executor.llm")
	ctx, span := tracer.Start(ctx, "combineResults",
		trace.WithAttributes(
			attribute.Int("results_count", len(results)),
		),
	)
	defer span.End()

	// Filter out results with errors
	var validResults []models.TaskResult
	for _, r := range results {
		if r.Error == nil && len(r.Result) > 0 {
			validResults = append(validResults, r)
		}
	}

	span.SetAttributes(attribute.Int("valid_results_count", len(validResults)))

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
		request.ResultProcessingOptions.Prompt,
		request.Model,
		request.ResultProcessingOptions.Config,
		combinedContent,
	)
	if err != nil {
		span.RecordError(err)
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
