package server

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	handlers "crawler/cmd/scraper/handlers"
	v1docs "crawler/docs/v1"
	internal "crawler/internal/scraper"
	"crawler/internal/scraper/clickhouse"
	"crawler/internal/scraper/config"
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/fetcher/cache"
	"crawler/internal/scraper/parser"
	"crawler/internal/scraper/server/middleware"
	"crawler/internal/scraper/state"
	"crawler/pkg/log"

	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"
)

func onStartup(ctx context.Context) error {
	log.S.Debug("Initializing application state")

	if config.C.Fetcher.EnableCache {
		log.S.Debug("Initializing MongoDB client")
		var err error
		state.AppState.MongoClient, err = cache.New(ctx)
		if err != nil {
			log.S.Debug(
				"Error in the MongoDB client initialization",
			)
			return err
		}
		log.S.Debug("MongoDB client initialized")
	}

	if config.C.Metadata.Output == "clickhouse" {
		log.S.Debug("Initializing ClickHouse client")
		var err error
		state.AppState.ClickHouseClient, err = clickhouse.New(
			config.C.Metadata.Connection.Host,
			config.C.Metadata.Connection.Port,
			config.C.Metadata.Connection.Database,
			config.C.Metadata.Connection.Username,
			config.C.Metadata.Connection.Password,
		)
		if err != nil {
			log.S.Debug(
				"Error in the ClickHouse client initialization",
			)
			return err
		}
		log.S.Debug("ClickHouse client initialized")

		log.S.Debug("Initializing metadata queue monitor")
		go state.AppState.ClickHouseClient.QueueMonitor(ctx)
		log.S.Debug("Metadata queue monitor has been launched")
	}

	log.S.Debug("Initializing Fetcher")
	state.AppState.Fetcher = fetcher.New(ctx, state.AppState.MongoClient)
	log.S.Debug("Fetcher initialized")

	log.S.Debug("Initializing Parser")
	state.AppState.Parser = parser.New()
	log.S.Debug("Parser initialized")

	log.S.Debug("Application state initialized")
	return nil
}

func onShutdown() {
	if state.AppState.Fetcher != nil {
		log.S.Debug("Shutting down Fetcher")
		state.AppState.Fetcher.Close()
		log.S.Debug("Fetcher shutdown complete")
	}

	if state.AppState.MongoClient != nil {
		log.S.Debug("Shutting down MongoDB client")
		err := state.AppState.MongoClient.Close()
		if err != nil {
			log.S.Debug("Error in MongoDB client shutdown")
		} else {
			log.S.Debug("MongoDB client shutdown complete")
		}
	}

	if state.AppState.ClickHouseClient != nil {
		log.S.Debug("Shutting down ClickHouse client")
		state.AppState.ClickHouseClient.Close()
		log.S.Debug("ClickHouse client shutdown complete")
	}
}

func Launch() {
	// debug or release
	gin.SetMode(config.C.Server.Mode)

	// server will run using this context
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()

	context.AfterFunc(ctx, onShutdown)

	// new gin server engine
	r := gin.New()
	if config.C.EnablePprof {
		pprof.Register(r)
	}

	devMws := []gin.HandlerFunc{
		middleware.TraceIdMiddleware([]string{internal.TRACE_ID_HEADER}),
		middleware.AccessLogMiddleware(),
	}

	devGroup := r.Group("", devMws...)
	{
		devGroup.GET("/ping", func(c *gin.Context) {
			v1routes.GetPing(c)
			c.JSON(http.StatusOK, c.Value("resp"))
		})
		devGroup.GET("/version", func(c *gin.Context) {
			v1routes.GetVersion(c)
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
		v1.GET("/ping", handlers.GetPing)
		v1.GET("/version", handlers.GetVersion)
		v1.GET("/delay", handlers.GetDelay)
		v1.GET("/parse", handlers.GetParse)
		v1.GET("/table", handlers.GetTable)
	}

	if config.C.EnableDocs {
		v1docs.SwaggerInfo.Version = config.C.Version
		r.GET("/swagger/*any", ginswagger.WrapHandler(swaggerfiles.Handler))
		r.GET("/docs", func(c *gin.Context) {
			c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
		})
		log.S.Debug("Added /docs endpoint")
	}

	// disable trusted proxy warning
	if err := r.SetTrustedProxies(nil); err != nil {
		log.S.Fatal(
			"Failed to configure trusted proxies settings",
		)
	}

	// create new server
	srv := &http.Server{
		Handler: r,
		Addr: fmt.Sprintf(
			"%s:%d",
			config.C.Server.Host,
			config.C.Server.Port,
		),
	}

	err := onStartup(ctx)
	if err != nil {
		log.S.Fatal(
			"Failed to initialize application",
		)
		return
	}

	// server runs in a goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			log.S.Fatal(
				"An error occurred, cannot listen for requests anymore",
			)
		}
	}()

	// listen for the interrupt signal
	<-ctx.Done()

	log.S.Info(
		"Shutting down gracefully, press Ctrl+C to force",
	)

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		time.Duration(config.C.Server.ShutdownTimeout)*time.Second,
	)

	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.S.Fatal(
			"Error while shutting down the server",
		)
	}
}
