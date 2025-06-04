package main

import (
	"context"
	"sync"

	"crawler/cmd/executor/handlers"
	"crawler/internal/discoverer"
	internal "crawler/internal/executor"
	"crawler/internal/executor/config"
	pubconfig "crawler/pkg/config"
	"crawler/pkg/execution"
	"crawler/pkg/log"
	"crawler/pkg/middleware"
	"crawler/pkg/server"

	_ "crawler/docs/v1/executor"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	_ "go.uber.org/automaxprocs"
	"go.uber.org/zap"
)

//	@title Crawler Executor
//	@description Crawler Executor is an extension of the old Orb Crawler.
//  You can use it to perform polite crawling and use some strategies of
//  crawling.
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

	execution.Launch(func(ctx context.Context, wg *sync.WaitGroup) {
		gin.SetMode(sharedCfg.Server.Mode)

		// NOTE(nrydanov): Container can panic later if some of the clients
		// can't be initialized. It's okay.
		clients := internal.ClientContainer{Cfg: cfg}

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

		channelState := internal.ChannelState{
			IncomingRequests: make(
				chan *internal.IncomingRequestEvent,
			),
			CrawlerRequests: make(
				chan *internal.ScraperRequestEvent,
			),
			ScraperResponses: make(
				chan *internal.ScraperResponseEvent,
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

		eventProcessor := internal.NewEventProcessor(
			initStateProvider(ctx, cfg, &clients),
			initEventProvider(ctx, cfg, channelState),
			initPubSubProvider(ctx, cfg, &clients),
			storageProvider,
			internal.RestyExecutor{
				// TODO(nrydanov): Adjust client settings here (see https://github.com/kiltia/crawler/issues/143)
				Client:     clients.GetResty(),
				Discoverer: discoverer,
				Config:     config.C.Crawler,
			},
			clients.GetResty(),
		)

		appState := internal.AppState{
			WaitGroup:      wg,
			Config:         &cfg,
			Channels:       channelState,
			EventProcessor: eventProcessor,
		}

		eventProcessor.StartWorkers(ctx, &appState, wg)

		mw := []gin.HandlerFunc{
			gzip.Gzip(gzip.DefaultCompression),
			middleware.ResponseHandler(sharedCfg.Server),
			middleware.ServerLimitMiddleware(sharedCfg.Server),
		}

		e := gin.New()

		g := e.Group("", mw...)
		{
			g.GET("/parse", func(c *gin.Context) {
				handlers.GetParse(c, &appState)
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
