package main

import (
	"context"
	"log"
	"os"
	"sync"

	"crawler/cmd/executor/handlers"
	"crawler/internal/discoverer"
	"crawler/internal/executor"
	"crawler/internal/executor/config"
	ep "crawler/internal/executor/eventprocessing"
	"crawler/internal/executor/llm"
	"crawler/internal/executor/messaging"
	"crawler/internal/executor/taskexecutor"
	pubconfig "crawler/pkg/config"
	"crawler/pkg/launch"
	pkglog "crawler/pkg/log"
	"crawler/pkg/middleware"
	"crawler/pkg/server"
	"crawler/pkg/telemetry"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"github.com/loopfz/gadgeto/tonic"
	"github.com/wI2L/fizz"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	_ "go.uber.org/automaxprocs"
	"go.uber.org/zap"
)

func main() {
	var sharedCfg pubconfig.Config
	var cfg config.Config
	if err := pubconfig.Load(&sharedCfg); err != nil {
		log.Fatalf("loading shared config: %v", err)
	}
	if err := pubconfig.Load(&cfg); err != nil {
		log.Fatalf("loading service config: %v", err)
	}

	pkglog.Init(&sharedCfg.Log)

	zap.S().
		Infow("Starting the Executor service", "release", os.Getenv("RELEASE"))

	launch.Launch(func(ctx context.Context, wg *sync.WaitGroup) {
		otelShutdown, err := telemetry.InitOTel(ctx, &sharedCfg.OTel)
		if err != nil {
			zap.S().Fatalw("initializing OpenTelemetry", zap.Error(err))
		}

		wg.Add(1)
		go func() {
			defer wg.Done()
			<-ctx.Done()
			if err := otelShutdown(context.Background()); err != nil {
				zap.S().Errorw("OpenTelemetry cleanup failed", zap.Error(err))
			}
		}()

		// NOTE(nrydanov): Container can panic later if some of the clients
		// can't be initialized. Maybe we need to reconsider this behaviour.
		clients := executor.NewClientContainer(&cfg)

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
				"initializing discoverer",
				"error", err,
			)
		} else {
			zap.S().Info("Discoverer initialized")
		}

		channels := ep.ChannelState{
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

		storageProvider := initStorageProvider(ctx, &cfg, clients)
		// NOTE(nrydanov): Currently the only one implementation
		pubsubProvider := initPubSubProvider(ctx, &cfg, clients)

		// NOTE(nrydanov): Underlying goroutine will automatically close on
		// pubsubProvider.Close() call.
		err = pubsubProvider.Listen()
		if err != nil {
			zap.S().Fatalw(
				"listening to pubsub",
				"error", err,
			)
		}

		// Clean up pubsub when context is cancelled
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-ctx.Done()
			if err := pubsubProvider.Close(); err != nil {
				zap.S().Errorw("closing pubsub provider", "error", err)
			}
		}()

		llmProcessor := llm.NewGeminiProcessor(
			clients.GetGemini(),
			cfg.Gemini.Timeout,
		)

		eventProcessor := ep.NewEventProcessor(
			initStateProvider(ctx, &cfg, clients),
			initEventProvider(ctx, &cfg, channels),
			initPubSubProvider(ctx, &cfg, clients),
			storageProvider,
			taskexecutor.NewRestyExecutor(
				clients.GetResty(),
				&cfg.Executor,
				&cfg.Redis,
				discoverer,
			),
			clients.GetResty(),
			llmProcessor,
			ep.CreateEventProcessorConfig(&cfg.Executor, cfg.Runtime),
		)

		zap.S().Info("Starting event processor workers")
		eventProcessor.StartWorkers(ctx, channels, wg)

		f := server.NewFizzEngine(&sharedCfg.Server)

		wg.Add(1)
		go func() {
			defer wg.Done()
			server.Serve(
				ctx,
				f,
				&sharedCfg,
				registerHandlers(&sharedCfg, &channels),
			)
		}()
		zap.S().Info("Application started")
	})
}

func registerHandlers(
	sharedCfg *pubconfig.Config,
	channels *ep.ChannelState,
) func(*fizz.Fizz) {
	mws := []gin.HandlerFunc{
		otelgin.Middleware(sharedCfg.OTel.ServiceName),
		gzip.Gzip(gzip.DefaultCompression),
		middleware.ServerLimitMiddleware(&sharedCfg.Server),
	}

	return func(f *fizz.Fizz) {
		grp := f.Group("", "LLM-Driven Tasks", "", mws...)
		{
			grp.GET("/parse", []fizz.OperationOption{
				fizz.Summary("Perform an Single-Page request to the website"),
				fizz.Description(
					"Scrape the web page on the given URL",
				),
			}, tonic.Handler(handlers.GetSingleRequest(channels), 200))
			grp.GET("/parse-wv", []fizz.OperationOption{
				fizz.Summary("Perform an Web Verification-like logic"),
				fizz.Description(
					"Parse the website, starting from the given URL, " +
						"scrape URLs, collect useful links and collect content from them",
				),
			}, tonic.Handler(handlers.GetWebVerificationRequest(channels), 200))
			grp.POST("/parse-llm", []fizz.OperationOption{
				fizz.Summary("Perform an generic LLM map-reduce request logic"),
				fizz.Description(
					"Parse the website, starting from the given URL, " +
						"scrape URLs, explore other pages, and perform the given task",
				),
			}, tonic.Handler(handlers.PostLLMRequest(channels), 200))
		}
	}
}
