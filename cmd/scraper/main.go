package main

import (
	"context"
	"sync"

	"crawler/cmd/scraper/handlers"
	"crawler/internal/scraper/config"
	ss "crawler/internal/scraper/server"
	pubconfig "crawler/pkg/config"
	"crawler/pkg/execution"
	"crawler/pkg/log"
	"crawler/pkg/middleware"
	"crawler/pkg/server"

	_ "crawler/docs/v1/scraper"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	_ "go.uber.org/automaxprocs"
	"go.uber.org/zap"
)

//	@title	Web Scraper
//	@version

//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							query
//	@name						api_key

func main() {
	var sharedCfg pubconfig.Config
	pubconfig.Load(&sharedCfg) // initialize the shared config
	pubconfig.Load(&config.C)  // initialize the service config

	log.Init(&sharedCfg.Log)

	traceIdHeader := "X-Trace-Id"

	execution.Launch(func(ctx context.Context, wg *sync.WaitGroup) {
		gin.SetMode(sharedCfg.Server.Mode)
		r := gin.New()

		mw := []gin.HandlerFunc{
			gzip.Gzip(gzip.DefaultCompression),
			middleware.ResponseHandler(sharedCfg.Server),
			middleware.TraceIdMiddleware([]string{traceIdHeader}),
			middleware.ServerLimitMiddleware(sharedCfg.Server),
		}

		// register handlers
		v1 := r.Group("", mw...)
		{
			v1.GET("/parse", handlers.GetParse)
			v1.GET("/table", handlers.GetTable)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := ss.OnStartup(ctx)
			if err != nil {
				zap.S().Fatalw("Failed to startup application", "error", err)
			}
			server.Start(ctx, r, &sharedCfg)
			ss.OnShutdown()
		}()
		zap.S().Info("Application started")
	})
}
