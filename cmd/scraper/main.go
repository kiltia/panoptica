package main

import (
	"context"
	"log"
	"sync"

	"crawler/cmd/scraper/handlers"
	"crawler/internal/clickhouse"
	"crawler/internal/scraper/config"
	ss "crawler/internal/scraper/server"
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

	f := server.NewFizzEngine(&sharedCfg.Server)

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
				zap.S().Errorw("OpenTelemetry clenup failed", zap.Error(err))
			}
		}()

		wg.Add(1)
		go func() {
			defer wg.Done()
			err := ss.OnStartup(ctx, &cfg)
			if err != nil {
				zap.S().Fatalw("startup application", "error", err)
			}
			server.Serve(ctx, f, &sharedCfg, registerHandlers(&sharedCfg, &cfg))
			ss.OnShutdown()
		}()
		zap.S().Info("Application started")
	})
}

func registerHandlers(
	sharedCfg *pubconfig.Config,
	cfg *config.Config,
) func(*fizz.Fizz) {
	var metadataProvider middleware.MetadataProvider
	switch cfg.Metadata.Output {
	case config.MetadataOutputClickhouse:
		var err error
		metadataProvider, err = clickhouse.NewClient(
			context.Background(),
			&cfg.Metadata,
		)
		if err != nil {
			log.Fatalf("initializing ClickHouse client: %v", err)
		}
	case config.MetadataOutputLogs:
		metadataProvider = &middleware.NoopMetadataProvider{}
	}
	return func(f *fizz.Fizz) {
		mw := []gin.HandlerFunc{
			otelgin.Middleware(sharedCfg.OTel.ServiceName),
			middleware.ServerLimitMiddleware(&sharedCfg.Server),
			gzip.Gzip(gzip.DefaultCompression),
			middleware.MetadataMiddleware(metadataProvider),
		}

		// register handlers
		grp := f.Group("", "", "", mw...)
		{
			grp.GET("/parse", []fizz.OperationOption{
				fizz.Summary("Parse the webpage and extract content"),
			}, tonic.Handler(handlers.GetParse, 200))
			grp.GET("/v2/parse", []fizz.OperationOption{
				fizz.Summary("Parse the webpage and extract content"),
			}, tonic.Handler(handlers.GetParseV2, 200))
			grp.GET("/table", []fizz.OperationOption{
				fizz.Summary("Parse the webpage and extract tables"),
			}, tonic.Handler(handlers.GetTable, 200))
		}
	}
}
