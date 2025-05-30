package main

import (
	"context"
	"net/http"
	"sync"

	"crawler/cmd/scraper/handlers"
	"crawler/internal/scraper/config"
	ss "crawler/internal/scraper/server"
	"crawler/internal/server"
	pubconfig "crawler/pkg/config"
	"crawler/pkg/execution"
	"crawler/pkg/log"
	"crawler/pkg/middleware"

	swaggerfiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	_ "go.uber.org/automaxprocs"
	"go.uber.org/zap"
)

//	@title	Web Crawler
//	@version

//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							query
//	@name						api_key

func main() {
	var sharedCfg pubconfig.Config
	pubconfig.Load(&sharedCfg) // initialize the shared config
	pubconfig.Load(&config.C)  // initialize the service config

	log.Init(sharedCfg.Log)

	traceIdHeader := "X-Trace-Id"

	execution.Launch(func(ctx context.Context, wg *sync.WaitGroup) {
		gin.SetMode(sharedCfg.Server.Mode)
		r := gin.New()

		devMws := []gin.HandlerFunc{
			middleware.TraceIdMiddleware([]string{traceIdHeader}),
		}
		devGroup := r.Group("", devMws...)
		{
			devGroup.GET("/ping", func(c *gin.Context) {
				handlers.GetPing(c)
				c.JSON(http.StatusOK, c.Value("resp"))
			})
			devGroup.GET("/version", func(c *gin.Context) {
				handlers.GetVersion(c)
				c.JSON(http.StatusOK, c.Value("resp"))
			})
			devGroup.GET(
				"/swagger/*any",
				ginswagger.WrapHandler(swaggerfiles.Handler),
			)
			devGroup.GET("/docs", func(c *gin.Context) {
				c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
			})
		}

		mw := []gin.HandlerFunc{
			gzip.Gzip(gzip.DefaultCompression),
			middleware.ResponseHandler(sharedCfg.Server),
			middleware.TraceIdMiddleware([]string{traceIdHeader}),
			middleware.ServerLimitMiddleware(sharedCfg.Server),
		}

		// register handlers
		v1 := r.Group("", mw...)
		{
			v1.GET("/delay", handlers.GetDelay)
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
			server.Start(ctx, r, sharedCfg.Server)
			ss.OnShutdown()
		}()
		zap.S().Info("Application started")
	})
}
