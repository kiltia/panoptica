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
			errors.ErrorTypeUnexpected,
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
	if err != nil {
		span.RecordError(err)
		result.Error = errors.New(
			errors.ErrorTypeComponent,
			"performing final url selection",
			errors.WithInner(err),
			errors.WithErrorCode(errors.ErrorCodeLLMError),
		)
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
		Debugw(
			"Processing results with LLM",
			"selected_urls_count", len(selected),
			"request", request,
		)
	result.ExecutionResult, err = llmProcessingStep(
		ctx,
		ep.llmProcessor,
		request,
		selected,
	)
	otelzap.S().
		Ctx(ctx).
		Debugw("Processed results with LLM", "selected_urls_count", len(selected))
	if err != nil {
		result.Error = errors.New(
			errors.ErrorTypeUnexpected,
			"performing final analysis",
			errors.WithErrorCode(errors.ErrorCodeLLMError),
			errors.WithInner(err),
		)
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
		URLHardLimit:     200,
		HeadlessStrategy: request.HeadlessMode,
		Request:          request,
		EnableDebug:      request.Debug,
	}
	debugCollector := urlfilter.NewDebugCollector(
		config.EnableDebug,
		config.Depth,
	)
	strat.AttachDebugCollector(debugCollector)
	filter := urlfilter.NewBaseScraperFilter(
		*robots,
		config.HeadlessStrategy,
		debugCollector,
	)

	traverser := NewPageTraverser(
		config,
		ep.state,
		ep.eventProvider,
		debugCollector,
		filter,
		strat,
	)

	result, err := traverser.TraversePages(ctx, config)
	if err != nil {
		span.RecordError(err)
		return executor.ExecutorResponse{
			Error: errors.New(
				errors.ErrorTypeUnexpected,
				"traversing pages",
				errors.WithInner(err),
			),
		}
	}
	span.SetAttributes(
		attribute.Int("traversed_pages_count", len(result.TraversedPages)),
	)

	return executor.ExecutorResponse{
		Responses: convertTraversedPages(result.TraversedPages),
		Error:     nil,
		DebugInfo: result.DebugSteps,
	}
}

func llmProcessingStep(
	ctx context.Context,
	llmProvider LLMProvider,
	request *executor.LLMExecutorRequest,
	responses []scraper.ScrapeResponse,
) (*executor.ExecutionResult, error) {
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
			8,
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
		8,
		func(chunk chunk) executor.TaskResult {
			return processChunk(ctx, llmProvider, request, chunk)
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

	return &executor.ExecutionResult{
		Results:       results,
		ReducedResult: combineResults(ctx, llmProvider, request, results),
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

				trimmed := strings.TrimSpace(chunkData)

				if trimmed != "" {
					out <- chunk{
						FinalURL:  r.FinalURL,
						ChunkData: trimmed,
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
	llmProvider LLMProvider,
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

	otelzap.S().Debugw(
		"Processing chunk with LLM provider",
		"prompt",
		request.PageProcessing.Prompt,
		"config",
		string(request.PageProcessing.Config),
	)

	resp, _, err := llmProvider.Process(
		ctx,
		request.PageProcessing.Prompt,
		request.Model,
		request.PageProcessing.Config,
		chunk.ChunkData,
	)

	otelzap.S().Debugw("Chunk LLM response", "response", string(resp))
	if err != nil {
		span.RecordError(err)
		return executor.TaskResult{
			SourceURL: chunk.FinalURL,
			Error:     fmt.Errorf("processing with llm provider: %w", err),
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
	llmProvider LLMProvider,
	request *executor.LLMExecutorRequest,
	results []executor.TaskResult,
) executor.TaskResult {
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
				errors.ErrorTypeUnexpected,
				"no valid results for final analysis",
			),
		}
	}

	// Combine results with better separator
	combinedContent := strings.Join(
		functools.Map(validResults, func(r executor.TaskResult) string {
			return string(r.Analysis)
		}),
		"\n---\n",
	)

	otelzap.S().Debugw(
		"Processing combined results with LLM provider",
		"prompt",
		request.ResultProcessing.Prompt,
		"config",
		string(request.ResultProcessing.Config),
	)
	analysis, _, err := llmProvider.Process(
		ctx,
		request.ResultProcessing.Prompt,
		request.Model,
		request.ResultProcessing.Config,
		combinedContent,
	)
	if err != nil {
		span.RecordError(err)
		return executor.TaskResult{
			Error: errors.New(
				errors.ErrorTypeUnexpected,
				"performing final analysis",
				errors.WithErrorCode(errors.ErrorCodeLLMError),
				errors.WithInner(err),
			),
		}
	}
	otelzap.S().Debugw("LLM final analysis", "response", string(analysis))

	return executor.TaskResult{Analysis: analysis}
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
