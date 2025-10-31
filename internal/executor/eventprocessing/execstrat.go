package eventprocessing

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"crawler/internal/executor/messaging"
	s "crawler/internal/executor/state"
	"crawler/pkg/errors"
	"crawler/pkg/executor"
	"crawler/pkg/headers"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"
	urlfilter "crawler/pkg/urls/filter"
	"crawler/pkg/util/channels"
	"crawler/pkg/util/functools"

	"github.com/temoto/robotstxt"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type chunk struct {
	FinalURL  string
	ChunkData string
}

type TraversedPages = map[urls.RawURL]scraper.ScrapeResponse

func GetExecutionHandler(request executor.Request) (ExecutionHandler, error) {
	switch request.(type) {
	case *executor.ExecutorRequest:
		return SingleExecutor, nil
	case *executor.LLMExecutorRequest:
		return LLMExecutor, nil
	case *executor.RecursiveRequest:
		return RecursiveExecutor, nil
	default:
		return nil, errors.New(
			errors.ErrorTypeUnexpected,
			"unexpected request type",
		)
	}
}

type ExecutionHandler func(
	ctx context.Context,
	ep *EventProcessor,
	ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
	strat URLSelectionStrategy,
) executor.ExecutorResponse

func SingleExecutor(
	ctx context.Context,
	ep *EventProcessor,
	ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
	_ URLSelectionStrategy,
) executor.ExecutorResponse {
	tracer := otel.Tracer("executor.handlers")
	ctx, span := tracer.Start(ctx, "singleHandler",
		trace.WithAttributes(
			attribute.String("request_id", ev.RequestID.String()),
			attribute.String("url", ev.Request.GetBaseRequest().URL),
		),
	)
	defer span.End()

	var err error
	request := ev.Request.(*executor.ExecutorRequest)

	middlewareCh := make(chan executor.ExecutorResponse)

	if err = ep.pubsub.Subscribe(ctx, fmt.Sprintf(
		"%s:%s:%s",
		s.CrawlingPrefix,
		ev.RequestID,
		s.RedisResponsePostfix,
	), func(msg []byte) {
		defer close(middlewareCh)
		if resp, err := ep.handlePubsubMessage(ctx, msg, ev.RequestID); err != nil {
			otelzap.S().Ctx(ctx).Errorw("handling pubsub message", "error", err)
			select {
			case middlewareCh <- executor.ExecutorResponse{Error: err}:
			case <-ctx.Done():
				return
			}
		} else {
			select {
			case middlewareCh <- executor.ExecutorResponse{
				Responses: []scraper.ScrapeResponse{*resp},
			}:
			case <-ctx.Done():
				return
			}
		}
	}); err != nil {
		return executor.ExecutorResponse{Error: errors.New(
			errors.ErrorTypeComponent,
			"subscribing to response",
			errors.WithInner(err),
			errors.WithErrorCode(errors.ErrorCodePubsubError),
		)}
	}

	scraperRequestEvent := messaging.ScraperRequestEvent{
		BaseEvent: messaging.BaseEvent{
			RequestID: ev.RequestID,
			Domain:    ev.Domain,
			Context:   ev.Context,
		},
	}

	if request.EnableCrawlDelay {
		scraperRequestEvent.SimpleWait = robots.FindGroup(
			// Temporary stub
			headers.HeadlessUserAgent,
		).CrawlDelay
		scraperRequestEvent.HeadlessWait = robots.FindGroup(
			headers.HeadlessUserAgent,
		).CrawlDelay
	}

	if err := ep.scheduleScraperRequest(
		ctx,
		scraperRequestEvent,
		request.EnableDomainLock,
	); err != nil {
		span.RecordError(err)
		return executor.ExecutorResponse{Error: err}
	}

	resp, ok := <-middlewareCh
	if !ok {
		return executor.ExecutorResponse{Error: errors.New(
			errors.ErrorTypeComponent,
			"middleware channel closed without response",
		)}
	}
	return resp
}

func LLMExecutor(
	ctx context.Context,
	ep *EventProcessor,
	ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
	strat URLSelectionStrategy,
) executor.ExecutorResponse {
	tracer := otel.Tracer("executor.handlers")
	ctx, span := tracer.Start(ctx, "llmHandler",
		trace.WithAttributes(
			attribute.String("request_id", ev.RequestID.String()),
			attribute.String("url", ev.Request.GetBaseRequest().URL),
		),
	)
	defer span.End()

	request := ev.Request.(*executor.LLMExecutorRequest)
	result := RecursiveExecutor(ctx, ep, ev, robots, strat)
	successURLs := make([]string, 0)
	for _, r := range result.Responses {
		if r.Error == nil {
			successURLs = append(successURLs, r.FinalURL)
		}
	}
	selectedUrls, _, err := ep.llmProcessor.ExtractUsefulUrls(
		ctx,
		request.URLSelection.Prompt,
		request.Model,
		request.URLSelection.Config,
		functools.Map(successURLs, func(u string) urls.ScrapedURL {
			return urls.ScrapedURL{Resolved: u}
		}),
	)

	otelzap.S().
		Ctx(ctx).
		Debugw("Extracted useful urls", "count", len(selectedUrls))
	if err != nil {
		span.RecordError(err)
		result.Error = err
		return result

	}
	span.SetAttributes(
		attribute.Int("selected_urls_count", len(selectedUrls)),
	)

	// NOTE(nrydanov): It is expected that ExtractUsefulUrls call returns
	// URLs in order of their importance
	selectedUrls = selectedUrls[:min(request.MaxUsefulUrls, len(selectedUrls))]

	selected := make([]scraper.ScrapeResponse, 0)
	for _, resp := range result.Responses {
		for _, url := range selectedUrls {
			if resp.FinalURL == url.Resolved {
				selected = append(selected, resp)
			}
		}
	}

	otelzap.S().
		Ctx(ctx).
		Debugw("Processing results with LLM", "selected_urls_count", len(selected))
	result.ExecutionResult, err = llmProcessingStep(
		ctx,
		ep,
		request,
		selected,
		ep.config,
	)
	otelzap.S().
		Ctx(ctx).
		Debugw("Processed results with LLM", "selected_urls_count", len(selected))
	if err != nil {
		span.RecordError(err)
	}

	return result
}

func RecursiveExecutor(
	ctx context.Context,
	ep *EventProcessor,
	ev messaging.IncomingRequestEvent,
	robots *robotstxt.RobotsData,
	strat URLSelectionStrategy,
) executor.ExecutorResponse {
	cfg := ep.config
	tracer := otel.Tracer("executor.handlers")
	ctx, span := tracer.Start(ctx, "llmHandler",
		trace.WithAttributes(
			attribute.String("request_id", ev.RequestID.String()),
			attribute.String("url", ev.Request.GetBaseRequest().URL),
		),
	)
	defer span.End()

	request := ev.Request.(executor.MapReduceRequest).GetRecursiveRequest()
	config := TraversalConfig{
		Domain:           ev.Domain,
		Depth:            request.Depth,
		StableURLs:       request.StableURLs,
		URLHardLimit:     cfg.TaskExecutor.UrlsHardLimit,
		HeadlessStrategy: request.HeadlessMode,
		Request:          request,
		EnableDebug:      request.Debug,
	}
	debugCollector := urlfilter.NewDebugCollector(
		config.EnableDebug,
		config.Depth,
	)
	strat.AttachDebugCollector(&debugCollector)
	filter := urlfilter.NewBaseScraperFilter(
		*robots,
		config.HeadlessStrategy,
		debugCollector,
	)

	traverser := NewPageTraverser(
		ep,
		config,
		robots,
		&debugCollector,
		&filter,
		strat,
	)

	result := traverser.TraversePages(ctx, config)
	if result.Error != nil {
		span.RecordError(result.Error)
	}
	span.SetAttributes(
		attribute.Int("traversed_pages_count", len(result.TraversedPages)),
	)

	return executor.ExecutorResponse{
		Responses: convertTraversedPages(result.TraversedPages),
		Error:     result.Error,
		DebugInfo: result.DebugSteps,
	}
}

func llmProcessingStep(
	ctx context.Context,
	ep *EventProcessor,
	request *executor.LLMExecutorRequest,
	responses []scraper.ScrapeResponse,
	cfg EventProcessorConfig,
) (*executor.ExecutionResult, error) {
	tracer := otel.Tracer("executor.llm")
	ctx, span := tracer.Start(ctx, "llmProcessingStep",
		trace.WithAttributes(
			attribute.Int("responses_count", len(responses)),
			attribute.Int(
				"grouping_strategy",
				int(request.GroupingStrategy),
			),
			attribute.String("model", request.Model),
		),
	)
	defer span.End()

	// Early validation
	if len(responses) == 0 {
		return nil, errors.New(
			errors.ErrorTypeUnexpected,
			"no responses to process",
		)
	}

	// Create chunks based on grouping strategy
	var chunks <-chan chunk
	switch request.GroupingStrategy {
	case executor.GroupingStrategyPage:
		chunks = channels.Map(
			ctx,
			channels.Stream(ctx, responses),
			cfg.Concurrency.LLMTaskParallelism,
			func(r scraper.ScrapeResponse) chunk {
				return chunk{
					FinalURL:  r.FinalURL,
					ChunkData: r.HtmlData.FullText,
				}
			},
		)
	case executor.GroupingStrategyChunk:
		chunks = createTextChunks(responses, request.ChunkSize)
	}

	// Process chunks through LLM
	processed := channels.Map(
		ctx,
		chunks,
		cfg.Concurrency.LLMTaskParallelism,
		func(chunk chunk) executor.TaskResult {
			return processChunk(ctx, ep, request, chunk)
		},
	)

	// Collect results
	var results []executor.TaskResult
	for r := range processed {
		results = append(results, r)
	}

	span.SetAttributes(attribute.Int("chunks_processed", len(results)))

	if len(results) == 0 {
		return nil, errors.New(
			errors.ErrorTypeUnexpected,
			"no results produced from chunks",
		)
	}

	// Combine results for final analysis
	finalResult, err := combineResults(ctx, ep, request, results)
	if err != nil {
		span.RecordError(err)
	}
	return &executor.ExecutionResult{
		Results:       results,
		ReducedResult: finalResult,
	}, nil
}

// createTextChunks creates a stream of text chunks from responses
func createTextChunks(
	responses []scraper.ScrapeResponse,
	chunkSize int,
) <-chan chunk {
	out := make(chan chunk)
	go func() {
		defer close(out)
		for _, r := range responses {
			text := r.HtmlData.FullText
			if len(text) == 0 {
				continue
			}

			// Create chunks without creating duplicate last chunk
			for i := 0; i < len(text); i += chunkSize {
				end := min(i+chunkSize, len(text))
				chunkData := text[i:end]

				if strings.TrimSpace(chunkData) != "" {
					out <- chunk{
						FinalURL:  r.FinalURL,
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
	request *executor.LLMExecutorRequest,
	chunk chunk,
) executor.TaskResult {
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
		return executor.TaskResult{
			SourceURL: chunk.FinalURL,
			Error:     err,
		}
	}

	resp, _, err := ep.llmProcessor.Process(
		ctx,
		request.PageProcessing.Prompt,
		request.Model,
		request.PageProcessing.Config,
		chunk.ChunkData,
	)
	if err != nil {
		span.RecordError(err)
		return executor.TaskResult{
			SourceURL: chunk.FinalURL,
			Error:     fmt.Errorf("LLM processing failed: %w", err),
		}
	}

	return executor.TaskResult{
		SourceURL: chunk.FinalURL,
		Analysis:  resp,
	}
}

// combineResults combines individual chunk results into final analysis
func combineResults(
	ctx context.Context,
	ep *EventProcessor,
	request *executor.LLMExecutorRequest,
	results []executor.TaskResult,
) (executor.TaskResult, error) {
	tracer := otel.Tracer("executor.llm")
	ctx, span := tracer.Start(ctx, "combineResults",
		trace.WithAttributes(
			attribute.Int("results_count", len(results)),
		),
	)
	defer span.End()

	// Filter out results with errors
	var validResults []executor.TaskResult
	for _, r := range results {
		if r.Error == nil && len(r.Analysis) > 0 {
			validResults = append(validResults, r)
		}
	}

	span.SetAttributes(attribute.Int("valid_results_count", len(validResults)))

	if len(validResults) == 0 {
		return executor.TaskResult{
			Error: errors.New(
				errors.ErrorTypeComponent,
				"no valid results for final analysis",
			),
		}, nil
	}

	// Combine results with better separator
	combinedContent := strings.Join(
		functools.Map(validResults, func(r executor.TaskResult) string {
			return string(r.Analysis)
		}),
		"\n---\n",
	)

	analysis, _, err := ep.llmProcessor.Process(
		ctx,
		request.ResultProcessing.Prompt,
		request.Model,
		request.ResultProcessing.Config,
		combinedContent,
	)
	if err != nil {
		span.RecordError(err)
		return executor.TaskResult{
			Error: fmt.Errorf("final analysis failed: %w", err),
		}, nil
	}

	return executor.TaskResult{Analysis: analysis}, nil
}

func convertTraversedPages(
	traversedPages TraversedPages,
) []scraper.ScrapeResponse {
	var responses []scraper.ScrapeResponse
	for _, r := range traversedPages {
		responses = append(responses, r)
	}
	slices.SortFunc(responses, func(a, b scraper.ScrapeResponse) int {
		if a.MainPage {
			return -1
		} else if b.MainPage {
			return 1
		}
		return 0
	})
	return responses
}
