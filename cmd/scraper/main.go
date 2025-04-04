package main

import (
	"context"
	"net/http"
	"os"
	"sync"

	"crawler/cmd/scraper/handlers"
	internal "crawler/internal/scraper"
	"crawler/internal/scraper/config"
	ss "crawler/internal/scraper/server"
	"crawler/internal/scraper/server/middleware"
	"crawler/internal/server"
	"crawler/pkg/execution"
	"crawler/pkg/log"

	swaggerfiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"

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

	config.Load(os.Getenv("CONFIG_FILE"))

	execution.Launch(func(ctx context.Context, wg *sync.WaitGroup) {
		r := gin.New()

		devMws := []gin.HandlerFunc{
			middleware.TraceIdMiddleware([]string{internal.TRACE_ID_HEADER}),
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
			devGroup.GET("/swagger/*any", ginswagger.WrapHandler(swaggerfiles.Handler))
			devGroup.GET("/docs", func(c *gin.Context) {
				c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
			})
		}
		mw := []gin.HandlerFunc{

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
			ss.OnStartup(ctx)
			server.Start(r, ctx)
			ss.OnShutdown()
		}()
		log.S.Info("Application started")
	})
}
