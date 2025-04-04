package main

import (
	"context"
	"sync"

	"crawler/cmd/scraper/handlers"
	internal "crawler/internal/scraper"
	"crawler/internal/scraper/server/middleware"
	"crawler/internal/server"
	"crawler/pkg/execution"
	"crawler/pkg/log"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	_ "go.uber.org/automaxprocs"
)

//	@title	Web Crawler
//	@version

//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							query
//	@name						api_key

func main() {

	execution.Launch(func(ctx context.Context, wg *sync.WaitGroup) {
		r := gin.New()

		r.Use(
			gzip.Gzip(gzip.DefaultCompression),
			middleware.ResponseHandler(),
			middleware.TraceIdMiddleware([]string{internal.TRACE_ID_HEADER}),
			middleware.AuthMiddleware([]string{
				"^/ping$",
				"^/version$",
				"^/swagger/.*$",
				"^/docs$",
				"^/debug/pprof/.*$",
			}),
			middleware.ServerLimitMiddleware(),
		)

		// register handlers
		g := r.Group("")
		{
			g.GET("/ping", handlers.GetPing)
			g.GET("/version", handlers.GetVersion)
			g.GET("/delay", handlers.GetDelay)
			g.GET("/parse", handlers.GetParse)
			g.GET("/table", handlers.GetTable)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			server.Start(r, ctx)
		}()
		log.S.Info("Application started")
	})
}
