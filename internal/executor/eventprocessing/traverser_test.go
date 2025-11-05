package eventprocessing

import (
	"context"
	"testing"

	"crawler/internal/executor/eventprovider"
	"crawler/internal/executor/messaging"
	"crawler/internal/executor/state"
	"crawler/pkg/config"
	"crawler/pkg/executor"
	"crawler/pkg/log"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"
	urlfilter "crawler/pkg/urls/filter"

	"github.com/stretchr/testify/assert"
	"github.com/temoto/robotstxt"
	"go.uber.org/zap"
)

func TestPageTraverser(t *testing.T) {
	ctx := context.Background()
	stateProvider := state.NewInMemoryState()
	eventProvider := &eventprovider.BareEventProvider{
		IncomingRequests: make(chan messaging.IncomingRequestEvent),
	}
	t1 := "Market"
	t2 := "Company"
	t3 := "About"
	go func() {
		for ev := range eventProvider.IncomingRequests {
			go func() {
				ev.CallbackCh <- executor.ExecutorResponse{
					Responses: []scraper.ScrapeResponse{
						{
							FetchResult: scraper.FetchResult{
								FinalURL: ev.Request.GetBaseRequest().URL,
							},
							ParserResult: scraper.ParserResult{
								HtmlData: scraper.HTMLData{
									Urls: []urls.ScrapedURL{
										{
											Resolved:   "https://example.com/market",
											AnchorText: &t1,
											TagName:    "a",
											Type:       "href",
										},
										{
											Resolved:   "https://example.com/company",
											AnchorText: &t2,
											TagName:    "a",
											Type:       "href",
										},
										{
											Resolved:   "https://example.com/about",
											AnchorText: &t3,
											TagName:    "a",
											Type:       "href",
										},
									},
								},
							},
						},
					},
				}
				close(ev.CallbackCh)
			}()
		}
	}()

	log.Init(&config.LogConfig{Level: zap.NewAtomicLevelAt(zap.DebugLevel)})
	config := TraversalConfig{
		Domain:           "example.com",
		Depth:            2,
		StableURLs:       false,
		URLHardLimit:     10,
		HeadlessStrategy: scraper.ModeSimple,
		Request: &executor.RecursiveRequest{
			Depth:         2,
			MaxUsefulUrls: 20,
			StableURLs:    true,
			ExecutorRequest: executor.ExecutorRequest{
				ScrapeRequest: scraper.ScrapeRequest{
					URL: "https://example.com",
				},
			},
		},
		EnableDebug: false,
	}
	strat := NewRecursiveStrategy(20)
	collector := urlfilter.NewDebugCollector(true, 3)
	pt := NewPageTraverser(
		config,
		stateProvider,
		eventProvider,
		urlfilter.NewDebugCollector(true, 3),
		urlfilter.NewBaseScraperFilter(
			robotstxt.RobotsData{},
			scraper.ModeSimple,
			collector,
		),
		strat,
	)
	result, err := pt.TraversePages(ctx, config)
	assert.NoError(t, err)
	assert.Len(t, result.TraversedPages, 4)
	for _, u := range result.TraversedPages {
		assert.Nil(t, u.Error)
	}
}
