package eventprocessing

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"crawler/pkg/errors"
	"crawler/pkg/executor"
	"crawler/pkg/executor/debug"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"
	urlfilter "crawler/pkg/urls/filter"

	"github.com/temoto/robotstxt"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// URLSelectionStrategy defines how URLs are selected at each depth level
type URLSelectionStrategy interface {
	SelectURLs(
		ctx context.Context,
		depth int,
		filteredURLs []urls.ScrapedURL,
		traversedPages TraversedPages,
		debugCollector urlfilter.DebugCollector,
		filter *urlfilter.BaseScraperFilter,
	) ([]urls.ScrapedURL, error)
}

// PageTraverser handles the common logic of traversing pages with different URL selection strategies
type PageTraverser struct {
	eventProcessor    *EventProcessor
	robots            *robotstxt.RobotsData
	selectionStrategy URLSelectionStrategy
}

// TraversalConfig contains configuration for page traversal
type TraversalConfig struct {
	Domain           string
	Depth            int
	StableURLs       bool // Whether to apply stable sorting for deterministic results
	URLHardLimit     int
	HeadlessStrategy scraper.HeadlessStrategy
	Request          executor.MapReduceRequest
	EnableDebug      bool
}

// TraversalResult contains the results of page traversal
type TraversalResult struct {
	TraversedPages TraversedPages
	DebugSteps     []debug.DebugStep
	Error          error
}

func NewPageTraverser(
	ep *EventProcessor,
	robots *robotstxt.RobotsData,
	strategy URLSelectionStrategy,
) *PageTraverser {
	return &PageTraverser{
		eventProcessor:    ep,
		robots:            robots,
		selectionStrategy: strategy,
	}
}

func (pt *PageTraverser) TraversePages(
	ctx context.Context,
	config TraversalConfig,
) TraversalResult {
	tracer := otel.Tracer("executor.traverser")
	ctx, span := tracer.Start(ctx, "TraversePages",
		trace.WithAttributes(
			attribute.String(
				"starting_url",
				config.Request.GetBaseRequest().URL,
			),
			attribute.Int("max_depth", config.Depth),
			attribute.String("domain", config.Domain),
			attribute.Bool("stable_urls", config.StableURLs),
		),
	)
	defer span.End()

	// Initialize traversal state
	startingURL := config.Request.GetBaseRequest().URL
	foundURLs := map[urls.RawURL]urls.ScrapedURL{
		startingURL: {ResolvedURL: startingURL, Original: startingURL},
	}

	debugCollector := urlfilter.NewDebugCollector(
		config.EnableDebug,
		config.Depth,
	)
	traversedPages := make(TraversedPages)
	filter := urlfilter.NewBaseScraperFilter(
		*pt.robots,
		config.HeadlessStrategy,
		debugCollector,
	)

	// Main traversal loop
	for d := range config.Depth {
		result := pt.processDepthLevel(
			ctx,
			d,
			foundURLs,
			traversedPages,
			debugCollector,
			&filter,
			config,
		)

		if result.Error != nil {
			return TraversalResult{
				TraversedPages: traversedPages,
				DebugSteps:     debugCollector.GetSteps(),
				Error:          result.Error,
			}
		}

		foundURLs = result.NextFoundURLs

		// Break if no more URLs to process
		if len(foundURLs) == 0 {
			break
		}
	}

	return TraversalResult{
		TraversedPages: traversedPages,
		DebugSteps:     debugCollector.GetSteps(),
	}
}

type depthProcessingResult struct {
	NextFoundURLs map[urls.RawURL]urls.ScrapedURL
	Error         error
}

func (pt *PageTraverser) processDepthLevel(
	ctx context.Context,
	depth int,
	foundURLs map[urls.RawURL]urls.ScrapedURL,
	traversedPages TraversedPages,
	debugCollector urlfilter.DebugCollector,
	filter *urlfilter.BaseScraperFilter,
	config TraversalConfig,
) depthProcessingResult {
	var err error
	foundSlice := slices.Collect(maps.Keys(foundURLs))
	availableURLs := slices.Collect(maps.Values(foundURLs))
	// Preprocess URLs before strategy selection
	availableURLs = pt.preprocess(availableURLs, config.StableURLs)
	debugCollector.Add(
		depth,
		debug.KeyAvailable,
		slices.Collect(maps.Values(foundURLs))...)

	otelzap.S().Ctx(ctx).Debugw(
		"Started new stage of scraping",
		"depth", depth,
		"n_responses", len(traversedPages),
	)

	filter.Add(foundSlice)
	filteredURLs, err := pt.applyBaseFiltering(
		depth,
		availableURLs,
		traversedPages,
		filter,
	)
	debugCollector.Add(depth, debug.KeyPrefiltered, filteredURLs...)
	if err != nil {
		return depthProcessingResult{Error: err}
	}

	// Apply URL selection strategy
	selectedURLs, err := pt.selectionStrategy.SelectURLs(
		ctx,
		depth,
		filteredURLs,
		traversedPages,
		debugCollector,
		filter,
	)
	// Postprocess URLs after strategy selection
	selectedURLs = pt.postprocess(
		selectedURLs,
		config.StableURLs,
		config.URLHardLimit,
	)
	debugCollector.Add(depth, debug.KeySuggested, selectedURLs...)
	if err != nil {
		return depthProcessingResult{Error: err}
	}
	selectedURLs, err = pt.applyBaseFiltering(
		depth,
		selectedURLs,
		traversedPages,
		filter,
	)
	if err != nil {
		return depthProcessingResult{Error: err}
	}
	debugCollector.Add(depth, debug.KeySelected, selectedURLs...)

	if len(selectedURLs) == 0 {
		return depthProcessingResult{
			NextFoundURLs: map[urls.RawURL]urls.ScrapedURL{},
		}
	}

	otelzap.S().Ctx(ctx).Debugw(
		"Selected URLs for scraping",
		"count",
		len(selectedURLs),
		"urls",
		selectedURLs,
	)

	// Emit requests and process responses
	return pt.processRequests(
		ctx,
		depth,
		selectedURLs,
		traversedPages,
		filter,
		config,
	)
}

func (pt *PageTraverser) applyBaseFiltering(
	depth int,
	URLs []urls.ScrapedURL,
	traversedPages TraversedPages,
	filter *urlfilter.BaseScraperFilter,
) ([]urls.ScrapedURL, error) {
	var filteredURLs []urls.ScrapedURL

	if depth == 0 {
		// First level: no filtering, use main page URL
		filteredURLs = append(filteredURLs, URLs...)
	} else {
		// Apply base filtering for subsequent levels
		var err error
		filteredURLs, err = filter.Filter(
			depth,
			URLs,
			traversedPages,
		)
		if err != nil {
			return nil, errors.New(
				errors.ErrorTypeUnexpected,
				"filtering URLs",
				errors.WithInner(err),
			)
		}
	}

	return filteredURLs, nil
}

func (pt *PageTraverser) preprocess(
	urlsList []urls.ScrapedURL,
	stableURLs bool,
) []urls.ScrapedURL {
	// Apply stable sorting before strategy selection for deterministic results
	if stableURLs {
		slices.SortFunc(urlsList, func(a, b urls.ScrapedURL) int {
			return strings.Compare(a.ResolvedURL, b.ResolvedURL)
		})
	}

	return urlsList
}

func (pt *PageTraverser) postprocess(
	urlsList []urls.ScrapedURL,
	stableURLs bool,
	hardLimit int,
) []urls.ScrapedURL {
	// Apply stable sorting after strategy selection if needed
	if stableURLs {
		slices.SortFunc(urlsList, func(a, b urls.ScrapedURL) int {
			return strings.Compare(a.ResolvedURL, b.ResolvedURL)
		})
	}

	// Apply hard limit (safety limit that overrides everything)
	if len(urlsList) > hardLimit {
		urlsList = urlsList[:hardLimit]
	}

	return urlsList
}

func (pt *PageTraverser) processRequests(
	ctx context.Context,
	depth int,
	selectedURLs []urls.ScrapedURL,
	traversedPages TraversedPages,
	filter *urlfilter.BaseScraperFilter,
	config TraversalConfig,
) depthProcessingResult {
	scraped, err := pt.eventProcessor.createResponseStream(
		ctx,
		selectedURLs,
		config.Request,
		config.Domain,
	)
	if err != nil {
		return depthProcessingResult{Error: err}
	}

	// Process responses
	nextFoundURLs := map[urls.RawURL]urls.ScrapedURL{}

	for resp := range scraped {
		if resp.Error != nil {
			return depthProcessingResult{Error: resp.Error}
		}

		if len(resp.Responses) == 0 {
			return depthProcessingResult{
				Error: errors.New(
					errors.ErrorTypeUnexpected,
					"no responses from scraper with empty error",
				),
			}
		}

		r := resp.Responses[0]

		// Handle first depth specially
		if depth == 0 {
			if err := pt.handleMainPage(r, filter); err != nil {
				return depthProcessingResult{Error: err}
			}
			r.MainPage = true
		}

		if _, ok := traversedPages[r.FinalURL]; !ok {
			traversedPages[r.FinalURL] = r
		} else {
			otelzap.S().Ctx(ctx).Warnw("Duplicate response", "url", r.FinalURL)
		}

		// Extract URLs for next iteration
		for _, u := range r.HTMLData.Urls {
			nextFoundURLs[u.ResolvedURL] = u
		}
	}

	otelzap.Ctx(ctx).
		Debug(fmt.Sprintf("Processed %d responses", len(traversedPages)))

	return depthProcessingResult{
		NextFoundURLs: nextFoundURLs,
		Error:         nil,
	}
}

func (pt *PageTraverser) handleMainPage(
	response scraper.ScrapeResponse,
	filter *urlfilter.BaseScraperFilter,
) error {
	if response.Error != nil {
		return nil // Allow main page errors to be handled by caller
	}

	mainPage, parseErr := urls.ParseRawURL(response.FinalURL)
	if parseErr != nil {
		return errors.New(
			errors.ErrorTypeUnexpected,
			"parsing main page URL",
			errors.WithInner(parseErr),
		)
	}

	filter.SetMainPageURL(mainPage)
	return nil
}

// WebVerificationStrategy implements URLSelectionStrategy for web verification
type WebVerificationStrategy struct {
	maxUsefulUrls int
}

func NewWebVerificationStrategy(maxUsefulUrls int) *WebVerificationStrategy {
	return &WebVerificationStrategy{
		maxUsefulUrls: maxUsefulUrls,
	}
}

func (wv *WebVerificationStrategy) SelectURLs(
	ctx context.Context,
	depth int,
	filteredURLs []urls.ScrapedURL,
	traversedPages TraversedPages,
	debugCollector urlfilter.DebugCollector,
	filter *urlfilter.BaseScraperFilter,
) ([]urls.ScrapedURL, error) {
	if depth == 0 {
		return filteredURLs, nil
	}

	// Use priority-based selection for web verification with maxUsefulUrls limit
	return urls.GetPriorityLinks(filteredURLs, wv.maxUsefulUrls), nil
}

// LLMStrategy implements URLSelectionStrategy for LLM-based selection
type LLMStrategy struct {
	llmProcessor  LLMProcessor
	request       *executor.LLMExecutorRequest
	maxUsefulUrls int
}

func NewLLMStrategy(
	llmProcessor LLMProcessor,
	request *executor.LLMExecutorRequest,
	maxUsefulUrls int,
) *LLMStrategy {
	return &LLMStrategy{
		llmProcessor:  llmProcessor,
		request:       request,
		maxUsefulUrls: maxUsefulUrls,
	}
}

func (llm *LLMStrategy) SelectURLs(
	ctx context.Context,
	depth int,
	filteredURLs []urls.ScrapedURL,
	traversedPages TraversedPages,
	debugCollector urlfilter.DebugCollector,
	filter *urlfilter.BaseScraperFilter,
) ([]urls.ScrapedURL, error) {
	if depth == 0 {
		return filteredURLs, nil
	}

	if len(filteredURLs) == 0 {
		return filteredURLs, nil
	}

	// Apply LLM-based URL selection
	selectedURLs, prompt, err := llm.llmProcessor.ExtractUsefulUrls(
		ctx,
		llm.request.URLSelectionOptions.Prompt,
		llm.request.Model,
		llm.request.URLSelectionOptions.Config,
		filteredURLs,
	)
	if err != nil {
		return nil, err
	}

	debugCollector.AddLLMData(depth, prompt)
	debugCollector.Add(depth, debug.KeySelected, selectedURLs...)

	// Apply post-LLM filtering to ensure LLM didn't add unexpected URLs
	selectedURLs, err = filter.Filter(
		depth,
		selectedURLs,
		traversedPages,
	)
	if err != nil {
		return nil, errors.New(
			errors.ErrorTypeUnexpected,
			"post-LLM filtering URLs",
			errors.WithInner(err),
		)
	}

	// Apply maxUsefulUrls limit for LLM strategy
	if len(selectedURLs) > llm.maxUsefulUrls {
		selectedURLs = selectedURLs[:llm.maxUsefulUrls]
	}

	return selectedURLs, nil
}

// LLMProcessor interface to avoid circular dependencies
type LLMProcessor interface {
	ExtractUsefulUrls(
		ctx context.Context,
		prompt string,
		model string,
		config json.RawMessage,
		urls []urls.ScrapedURL,
	) ([]urls.ScrapedURL, string, error)
}
