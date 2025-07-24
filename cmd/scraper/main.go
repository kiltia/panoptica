package main

import (
	"context"
	"sync"

	"crawler/cmd/scraper/handlers"
	"crawler/internal/scraper/config"
	ss "crawler/internal/scraper/server"
	pubconfig "crawler/pkg/config"
	"crawler/pkg/launch"
	"crawler/pkg/log"
	"crawler/pkg/middleware"
	"crawler/pkg/server"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"github.com/loopfz/gadgeto/tonic"
	"github.com/wI2L/fizz"
	_ "go.uber.org/automaxprocs"
	"go.uber.org/zap"
)

func main() {
	var sharedCfg pubconfig.Config
	pubconfig.Load(&sharedCfg) // initialize the shared config
	pubconfig.Load(&config.C)  // initialize the service config

	log.Init(&sharedCfg.Log)

	f := server.NewFizzEngine(&sharedCfg.Server)

	launch.Launch(func(ctx context.Context, wg *sync.WaitGroup) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := ss.OnStartup(ctx)
			if err != nil {
				zap.S().Fatalw("Failed to startup application", "error", err)
			}
			server.Serve(ctx, f, &sharedCfg, registerHandlers(&sharedCfg))
			ss.OnShutdown()
		}()
		zap.S().Info("Application started")
	})
}

func registerHandlers(
	sharedCfg *pubconfig.Config,
) func(*fizz.Fizz) {
	return func(f *fizz.Fizz) {
		mw := []gin.HandlerFunc{
			gzip.Gzip(gzip.DefaultCompression),
			middleware.ServerLimitMiddleware(sharedCfg.Server),
		}

		// register handlers
		grp := f.Group("", "", "", mw...)
		{
			grp.GET("/parse", []fizz.OperationOption{
				fizz.Summary("Parse the webpage and extract content"),
			}, tonic.Handler(handlers.GetParse, 200))
			grp.GET("/table", []fizz.OperationOption{
				fizz.Summary("Parse the webpage and extract tables"),
			}, tonic.Handler(handlers.GetTable, 200))
		}
	}
}
