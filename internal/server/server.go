package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	v1docs "crawler/docs/v1"
	"crawler/internal"
	"crawler/internal/clickhouse"
	"crawler/internal/config"
	"crawler/internal/fetcher"
	"crawler/internal/fetcher/cache"
	"crawler/internal/log"
	"crawler/internal/parser"
	"crawler/internal/server/middleware"
	v1routes "crawler/internal/server/routes/v1"
	"crawler/internal/state"

	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"
)

func onStartup(ctx context.Context) error {
	l := log.L().Tag(log.TagStartup)
	log.S.Debug("Initializing application state", l)

	if config.C.Fetcher.EnableCache {
		log.S.Debug("Initializing MongoDB client", l)
		var err error
		state.AppState.MongoClient, err = cache.New(ctx)
		if err != nil {
			log.S.Debug(
				"Error in the MongoDB client initialization",
				l.Error(err),
			)
			return err
		}
		log.S.Debug("MongoDB client initialized", l)
	}

	if config.C.Metadata.Output == "clickhouse" {
		log.S.Debug("Initializing ClickHouse client", l)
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
				l.Error(err),
			)
			return err
		}
		log.S.Debug("ClickHouse client initialized", l)

		log.S.Debug("Initializing metadata queue monitor", l)
		go state.AppState.ClickHouseClient.QueueMonitor(ctx)
		log.S.Debug("Metadata queue monitor has been launched", l)
	}

	log.S.Debug("Initializing Fetcher", l)
	state.AppState.Fetcher = fetcher.New(ctx, state.AppState.MongoClient)
	log.S.Debug("Fetcher initialized", l)

	log.S.Debug("Initializing Parser", l)
	state.AppState.Parser = parser.New()
	log.S.Debug("Parser initialized", l)

	log.S.Debug("Application state initialized", l)
	return nil
}

func onShutdown() {
	l := log.L().Tag(log.TagShutdown)

	if state.AppState.Fetcher != nil {
		log.S.Debug("Shutting down Fetcher", l)
		state.AppState.Fetcher.Close()
		log.S.Debug("Fetcher shutdown complete", l)
	}

	if state.AppState.MongoClient != nil {
		log.S.Debug("Shutting down MongoDB client", l)
		err := state.AppState.MongoClient.Close()
		if err != nil {
			log.S.Debug("Error in MongoDB client shutdown", l.Error(err))
		} else {
			log.S.Debug("MongoDB client shutdown complete", l)
		}
	}

	if state.AppState.ClickHouseClient != nil {
		log.S.Debug("Shutting down ClickHouse client", l)
		state.AppState.ClickHouseClient.Close()
		log.S.Debug("ClickHouse client shutdown complete", l)
	}
}

func Launch() {
	l := log.L().Tag(log.TagStartup)

	// debug or release
	gin.SetMode(config.C.Server.Mode)

	// server will run using this context
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()

	// new gin server engine
	r := gin.New()
	r.Use(
		gzip.Gzip(gzip.DefaultCompression),
		middleware.ResponseHandler(),
		middleware.TraceIdMiddleware([]string{internal.TRACE_ID_HEADER}),
		middleware.AccessLogMiddleware(),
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
	v1 := r.Group("")
	{
		v1.GET("/ping", v1routes.GetPing)
		v1.GET("/version", v1routes.GetVersion)
		v1.GET("/delay", v1routes.GetDelay)
		v1.GET("/parse", v1routes.GetParse)
		v1.GET("/table", v1routes.GetTable)
	}

	if config.C.EnablePprof {
		pprof.Register(r)
	}
	if config.C.EnableDocs {
		v1docs.SwaggerInfo.Version = config.C.Version
		r.GET("/swagger/*any", ginswagger.WrapHandler(swaggerfiles.Handler))
		r.GET("/docs", func(c *gin.Context) {
			c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
		})
		log.S.Debug("Added /docs endpoint", l)
	}

	// disable trusted proxy warning
	if err := r.SetTrustedProxies(nil); err != nil {
		log.S.Fatal(
			"Failed to configure trusted proxies settings",
			l.Error(err),
		)
	}

	// create new server
	srv := &http.Server{
		Handler: r,
	}
	// setting onShutdown logic
	srv.RegisterOnShutdown(onShutdown)

	// create listener
	listener, err := net.Listen("tcp", fmt.Sprintf(
		"%s:%d",
		config.C.Server.Host,
		config.C.Server.Port,
	))
	defer func() {
		_ = listener.Close()
	}()

	l = l.Tag(log.TagServerRunning)

	if err != nil {
		log.S.Fatal("Failed to create listener", l.Error(err))
	}

	// perform startup logic
	err = onStartup(ctx)

	if err == nil {
		// server runs in a goroutine
		go func() {
			if err := srv.Serve(listener); err != nil &&
				err != http.ErrServerClosed {
				log.S.Fatal(
					"An error occurred, cannot listen for requests anymore",
					l.Error(err),
				)
			}
		}()

		// listen for the interrupt signal
		<-ctx.Done()

		l = l.Tag(log.TagShutdown)

		// restore default behavior on the interrupt signal and notify user of shutdown
		cancel()
		log.S.Info(
			"Shutting down gracefully, press Ctrl+C to force",
			l,
		)
		ctx, cancel = context.WithTimeout(
			context.Background(),
			time.Duration(config.C.Server.ShutdownTimeout)*time.Second,
		)
		defer cancel()
	}
	// perform shutdown logic
	if err := srv.Shutdown(ctx); err != nil {
		log.S.Error(
			"Server forced to shutdown",
			l,
		)
	}
}
