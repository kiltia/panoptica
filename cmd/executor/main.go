package main

import (
	"context"
	"os"
	"sync"

	"crawler/cmd/executor/handlers"
	"crawler/internal/discoverer"
	"crawler/internal/executor"
	"crawler/internal/executor/config"
	ep "crawler/internal/executor/eventprocessing"
	"crawler/internal/executor/llm"
	"crawler/internal/executor/messaging"
	pubconfig "crawler/pkg/config"
	"crawler/pkg/launch"
	"crawler/pkg/log"
	"crawler/pkg/middleware"
	"crawler/pkg/server"

	_ "crawler/docs/v1/executor"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	_ "go.uber.org/automaxprocs"
	"go.uber.org/zap"
)

//	@title Scraper Executor
//	@description Scraper Executor is an extension of the old Orb Scraper.
//  You can use it to perform polite scraping and use some advanced strategies
//	@version

// @securityDefinitions.apikey	ApiKeyAuth
// @in							query
// @name						api_key
func main() {
	var sharedCfg pubconfig.Config
	pubconfig.Load(&sharedCfg) // initialize the shared config
	pubconfig.Load(&config.C)  // initialize the service config
	cfg := config.C

	log.Init(&sharedCfg.Log)

	zap.S().
		Infow("Starting the Executor service", "release", os.Getenv("RELEASE"))

	launch.Launch(func(ctx context.Context, wg *sync.WaitGroup) {
		gin.SetMode(sharedCfg.Server.Mode)

		// NOTE(nrydanov): Container can panic later if some of the clients
		// can't be initialized. Maybe we need to reconsider this behaviour.
		clients := executor.ClientContainer{Cfg: cfg}

		zap.S().Debug("Initializing discoverer")
		discoverer, err := discoverer.NewFromFile(
			cfg.Discoverer.PathFeatureExtractorPath,
			cfg.Discoverer.TextFeatureExtractorPath,
			cfg.Discoverer.LogisticRegressionPath,
			cfg.Discoverer.LogregThreshold,
			cfg.Discoverer.UsefulLinkThreshold,
		)
		if err != nil {
			zap.S().Fatalw(
				"Error while initializing discoverer",
				"error", err,
			)
		} else {
			zap.S().Info("Discoverer initialized")
		}

		channelState := ep.ChannelState{
			IncomingRequests: make(
				chan messaging.IncomingRequestEvent,
			),
			ScraperRequests: make(
				chan messaging.ScraperRequestEvent,
			),
			ScraperResponses: make(
				chan messaging.ScraperResponseEvent,
			),
		}

		storageProvider := initStorageProvider(ctx, cfg, &clients)
		// NOTE(nrydanov): Currently the only one implementation
		pubsubProvider := initPubSubProvider(ctx, cfg, &clients)

		// NOTE(nrydanov): This goroutine will automatically close on
		// pubsubProvider.Close() call.
		go func() {
			err := pubsubProvider.Listen(ctx)
			if err != nil {
				zap.S().Fatalw(
					"Error while listening to pubsub",
					"error", err,
				)
			}
		}()

		llmProcessor := llm.NewGeminiProcessor(
			clients.GetGemini(),
			cfg.Gemini.Timeout,
		)

		eventProcessor := ep.NewEventProcessor(
			initStateProvider(ctx, cfg, &clients),
			initEventProvider(ctx, cfg, channelState),
			initPubSubProvider(ctx, cfg, &clients),
			storageProvider,
			ep.RestyExecutor{
				// TODO(nrydanov): Adjust client settings here (see https://github.com/kiltia/crawler/issues/143)
				Client:     clients.GetResty(),
				Discoverer: discoverer,
				Config:     config.C.Executor,
			},
			clients.GetResty(),
			llmProcessor,
			config.C.Runtime,
		)

		eventProcessor.StartWorkers(ctx, channelState, wg)

		mw := []gin.HandlerFunc{
			gzip.Gzip(gzip.DefaultCompression),
			middleware.ResponseHandler(sharedCfg.Server),
			middleware.ServerLimitMiddleware(sharedCfg.Server),
		}

		e := gin.New()

		g := e.Group("", mw...)
		{
			g.POST("/parse", func(c *gin.Context) {
				handlers.GetParse(c, &channelState)
			})
		}

		wg.Add(1)
		go func() {
			defer wg.Done()
			server.Start(ctx, e, &sharedCfg)
		}()
		zap.S().Info("Application started")
	})
}
