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
	) ([]urls.ScrapedURL, error)
	AttachDebugCollector(debugCollector *urlfilter.DebugCollector)
}

type BaseURLSelectionStrategy struct {
	debugCollector *urlfilter.DebugCollector
}

func (s *BaseURLSelectionStrategy) AttachDebugCollector(
	debugCollector *urlfilter.DebugCollector,
) {
	s.debugCollector = debugCollector
}

// PageTraverser handles the common logic of traversing pages with different URL selection strategies
type PageTraverser struct {
	stateProvider RequestStateProvider
	eventProvider EventProvider
	config        TraversalConfig
	strat         URLSelectionStrategy

	debug  *urlfilter.DebugCollector
	filter *urlfilter.BaseScraperFilter
}

// TraversalConfig contains configuration for page traversal
type TraversalConfig struct {
	Domain           string
	Depth            int
	StableURLs       bool // Whether to apply stable sorting for deterministic results
	URLHardLimit     int
	HeadlessStrategy scraper.HeadlessMode
	Request          executor.MapReduceRequest
	EnableDebug      bool
}

// TraversalResult contains the results of page traversal
type TraversalResult struct {
	TraversedPages TraversedPages
	DebugSteps     []debug.DebugStep
}

func NewPageTraverser(
	config TraversalConfig,
	stateProvider RequestStateProvider,
	eventProvider EventProvider,
	debugCollector *urlfilter.DebugCollector,
	filter *urlfilter.BaseScraperFilter,
	strat URLSelectionStrategy,
) *PageTraverser {
	return &PageTraverser{
		stateProvider: stateProvider,
		eventProvider: eventProvider,
		config:        config,
		debug:         debugCollector,
		filter:        filter,
		strat:         strat,
	}
}

func (pt *PageTraverser) TraversePages(
	ctx context.Context,
	config TraversalConfig,
) (*TraversalResult, error) {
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
	startURL := config.Request.GetBaseRequest().URL
	foundURLs := map[urls.RawURL]urls.ScrapedURL{
		startURL: {Resolved: startURL, Original: startURL},
	}

	traversedPages := make(TraversedPages)

	// Main traversal loop
	for d := range config.Depth {
		nextURLs, err := pt.startStage(
			ctx,
			d,
			foundURLs,
			traversedPages,
		)
		if err != nil {
			return nil, fmt.Errorf("on iteration: %w", err)
		}
		otelzap.S().Ctx(ctx).Debugw(
			"Iteration result",
			"depth",
			d,
			"url_count",
			len(nextURLs),
		)

		foundURLs = nextURLs

		// Break if no more URLs to process
		if len(foundURLs) == 0 {
			break
		}
	}

	return &TraversalResult{
		TraversedPages: traversedPages,
		DebugSteps:     pt.debug.GetSteps(),
	}, nil
}

func (pt *PageTraverser) startStage(
	ctx context.Context,
	depth int,
	foundURLs map[urls.RawURL]urls.ScrapedURL,
	traversedPages TraversedPages,
) (map[urls.RawURL]urls.ScrapedURL, error) {
	var err error
	foundSlice := slices.Collect(maps.Keys(foundURLs))
	availableURLs := slices.Collect(maps.Values(foundURLs))
	// Preprocess URLs before strategy selection
	availableURLs = pt.preprocess(availableURLs, pt.config.StableURLs)
	pt.debug.Add(
		depth,
		debug.KeyAvailable,
		slices.Collect(maps.Values(foundURLs))...)

	otelzap.S().Ctx(ctx).Debugw(
		"Started new stage of scraping",
		"depth", depth,
		"n_responses", len(traversedPages),
	)

	pt.filter.Add(foundSlice)
	otelzap.S().Ctx(ctx).Debugw(
		"Applying filtering before URL selection",
		"depth",
		depth,
		"url_count",
		len(availableURLs),
	)
	filteredURLs, err := pt.passOrFilter(
		depth,
		availableURLs,
		traversedPages,
	)
	pt.debug.Add(depth, debug.KeyPrefiltered, filteredURLs...)
	if err != nil {
		return nil, fmt.Errorf("filtering URLs: %w", err)
	}

	otelzap.S().Ctx(ctx).Debugw(
		"Selecting useful URLs",
		"depth",
		depth,
		"url_count",
		len(filteredURLs),
	)
	// Apply URL selection strategy
	selectedURLs, err := pt.strat.SelectURLs(
		ctx,
		depth,
		filteredURLs,
		traversedPages,
	)
	otelzap.S().Ctx(ctx).Debugw(
		"Selected URLs with strategy",
		"depth",
		depth,
		"url_count",
		len(selectedURLs),
	)
	if err != nil {
		return nil, fmt.Errorf("selecting URLs with strategy: %w", err)
	}
	otelzap.S().Ctx(ctx).Debugw(
		"Postprocessing URLs",
		"depth",
		depth,
		"url_count",
		len(selectedURLs),
	)
	// Postprocess URLs after strategy selection
	selectedURLs = pt.postprocess(
		selectedURLs,
	)
	pt.debug.Add(depth, debug.KeySuggested, selectedURLs...)
	otelzap.S().Ctx(ctx).Debugw(
		"Applying base filter after selection",
		"depth",
		depth,
		"url_count",
		len(selectedURLs),
	)
	selectedURLs, err = pt.passOrFilter(
		depth,
		selectedURLs,
		traversedPages,
	)
	otelzap.S().Ctx(ctx).Debugw(
		"Selected URLs for next iteration",
		"depth",
		depth,
		"url_count",
		len(selectedURLs),
	)
	if err != nil {
		return nil, fmt.Errorf("selecting URLs for next iteration: %w", err)
	}
	pt.debug.Add(depth, debug.KeySelected, selectedURLs...)

	if len(selectedURLs) == 0 {
		return nil, nil
	}

	otelzap.S().Ctx(ctx).Debugw(
		"Selected URLs for scraping",
		"count",
		len(selectedURLs),
	)

	otelzap.S().Ctx(ctx).Debugw("Processing requests", "depth", depth)
	// Emit requests and process responses
	return pt.processNewRequests(
		ctx,
		depth,
		selectedURLs,
		traversedPages,
	)
}

func (pt *PageTraverser) passOrFilter(
	depth int,
	URLs []urls.ScrapedURL,
	traversedPages TraversedPages,
) ([]urls.ScrapedURL, error) {
	var filteredURLs []urls.ScrapedURL

	if depth == 0 {
		// First level: no filtering, use main page URL
		filteredURLs = append(filteredURLs, URLs...)
	} else {
		// Apply base filtering for subsequent levels
		var err error
		filteredURLs, err = pt.filter.Filter(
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
			return strings.Compare(a.Resolved, b.Resolved)
		})
	}

	return urlsList
}

func (pt *PageTraverser) postprocess(
	urlsList []urls.ScrapedURL,
) []urls.ScrapedURL {
	// Apply stable sorting after strategy selection if needed
	if pt.config.StableURLs {
		slices.SortFunc(urlsList, func(a, b urls.ScrapedURL) int {
			return strings.Compare(a.Resolved, b.Resolved)
		})
	}

	// Apply hard limit (safety limit that overrides everything)
	if len(urlsList) > pt.config.URLHardLimit {
		urlsList = urlsList[:pt.config.URLHardLimit]
	}

	return urlsList
}

func (pt *PageTraverser) processNewRequests(
	ctx context.Context,
	depth int,
	selectedURLs []urls.ScrapedURL,
	traversedPages TraversedPages,
) (map[urls.RawURL]urls.ScrapedURL, error) {
	responses, err := CreateResponseStream(
		ctx,
		selectedURLs,
		pt.stateProvider,
		pt.eventProvider,
		pt.config.Request,
		pt.config.Domain,
	)
	if err != nil {
		return nil, fmt.Errorf("creating response stream: %w", err)
	}

	// Process responses
	nextURLs := map[urls.RawURL]urls.ScrapedURL{}

	for resp := range responses {
		otelzap.S().Ctx(ctx).Debugw("Processing response", "depth", depth)
		if resp.Error != nil {
			return nil, fmt.Errorf("handling response: %w", resp.Error)
		}

		if len(resp.Responses) == 0 {
			return nil, errors.New(
				errors.ErrorTypeUnexpected,
				"no responses from scraper with empty error",
			)
		}

		r := resp.Responses[0]

		// Handle first depth specially
		if depth == 0 && r.Error == nil {
			if err := pt.handleMainPage(r.FinalURL); err != nil {
				return nil, fmt.Errorf("handling main page: %w", err)
			}
			r.MainPage = true
		}

		if _, ok := traversedPages[r.FinalURL]; !ok {
			traversedPages[r.FinalURL] = r
		} else {
			otelzap.S().Ctx(ctx).Warnw("Duplicate response", "url", r.FinalURL)
		}

		// Extract URLs for next iteration
		for _, u := range r.HtmlData.Urls {
			nextURLs[u.Resolved] = u
		}
	}

	otelzap.Ctx(ctx).
		Debug(fmt.Sprintf(
			"Processed %d responses, collected %d new URLs",
			len(traversedPages),
			len(nextURLs),
		))

	return nextURLs, nil
}

func (pt *PageTraverser) handleMainPage(
	finalURL string,
) error {
	mainPage, parseErr := urls.ParseRawURL(finalURL)
	if parseErr != nil {
		return errors.New(
			errors.ErrorTypeUnexpected,
			"parsing main page URL",
			errors.WithInner(parseErr),
		)
	}

	pt.filter.SetMainPageURL(mainPage)
	return nil
}

// RecursiveStrategy implements URLSelectionStrategy for web verification
type RecursiveStrategy struct {
	BaseURLSelectionStrategy
	maxUsefulUrls int
}

func NewRecursiveStrategy(maxUsefulUrls int) *RecursiveStrategy {
	return &RecursiveStrategy{
		maxUsefulUrls: maxUsefulUrls,
	}
}

func (wv *RecursiveStrategy) SelectURLs(
	ctx context.Context,
	depth int,
	filteredURLs []urls.ScrapedURL,
	traversedPages TraversedPages,
) ([]urls.ScrapedURL, error) {
	if depth == 0 {
		return filteredURLs, nil
	}

	// Use priority-based selection for web verification with maxUsefulUrls limit
	return urls.GetPriorityLinks(filteredURLs, wv.maxUsefulUrls), nil
}

// LLMStrategy implements URLSelectionStrategy for LLM-based selection
type LLMStrategy struct {
	BaseURLSelectionStrategy
	llmProcessor   LLMProcessor
	options        executor.TaskOptions
	model          string
	maxUsefulUrls  int
	debugCollector *urlfilter.DebugCollector
}

func NewLLMStrategy(
	llmProcessor LLMProcessor,
	maxUsefulUrls int,
	options executor.TaskOptions,
	model string,
) *LLMStrategy {
	return &LLMStrategy{
		llmProcessor:  llmProcessor,
		maxUsefulUrls: maxUsefulUrls,
		options:       options,
		model:         model,
	}
}

func (llm *LLMStrategy) SelectURLs(
	ctx context.Context,
	depth int,
	filteredURLs []urls.ScrapedURL,
	traversedPages TraversedPages,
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
		llm.options.Prompt,
		llm.model,
		llm.options.Config,
		filteredURLs,
	)
	if err != nil {
		return nil, fmt.Errorf("extracting useful urls: %w", err)
	} else {
		otelzap.S().
			Ctx(ctx).
			Debugw("Extracted useful urls", "count", len(selectedURLs))
	}

	llm.debugCollector.AddLLMData(depth, prompt)
	llm.debugCollector.Add(depth, debug.KeySelected, selectedURLs...)

	// // Apply maxUsefulUrls limit for LLM strategy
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
