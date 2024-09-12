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
	"crawler/internal/monitor"
	"crawler/internal/parser"
	"crawler/internal/server/middleware"
	v1routes "crawler/internal/server/routes/v1"
	"crawler/internal/state"

	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"
	"golang.org/x/net/netutil"
)

func onStartup(ctx context.Context) error {
	logObject := log.L{Event: log.LogEventStartup}
	log.S.Debugw("Initializing application state", logObject)

	if config.AppConfig.Fetcher.EnableCache {
		log.S.Debugw("Initializing MongoDB client", logObject)
		var err error
		state.AppState.MongoClient, err = cache.New(ctx)
		if err != nil {
			logObject.Error = err
			log.S.Debugw(
				"Error in the MongoDB client initialization",
				logObject,
			)
			return err
		}
		log.S.Debugw("MongoDB client initialized", logObject)
	}

	if config.AppConfig.Metadata.Type == "clickhouse" {
		log.S.Debugw("Initializing ClickHouse client", logObject)
		var err error
		state.AppState.ClickHouseClient, err = clickhouse.New(
			config.AppConfig.Metadata.Connection.Host,
			config.AppConfig.Metadata.Connection.Port,
			config.AppConfig.Metadata.Connection.Database,
			config.AppConfig.Metadata.Connection.Username,
			config.AppConfig.Metadata.Connection.Password,
		)
		if err != nil {
			logObject.Error = err
			log.S.Debugw(
				"Error in the ClickHouse client initialization",
				logObject,
			)
			return err
		}
		log.S.Debugw("ClickHouse client initialized", logObject)

		log.S.Debugw("Initializing metadata queue monitor", logObject)
		go state.AppState.ClickHouseClient.QueueMonitor(ctx)
		log.S.Debugw("Metadata queue monitor has been launched", logObject)
	}

	log.S.Debugw("Initializing Fetcher", logObject)
	state.AppState.Fetcher = fetcher.New(ctx, state.AppState.MongoClient)
	log.S.Debugw("Fetcher initialized", logObject)

	log.S.Debugw("Initializing Parser", logObject)
	state.AppState.Parser = parser.New()
	log.S.Debugw("Parser initialized", logObject)

	log.S.Debugw("Initializing load monitor", logObject)
	state.AppState.LoadMonitor = monitor.New(ctx)
	if state.AppState.LoadMonitor == nil {
		log.S.Warnw(
			"Seems like your platform doesn't have /proc/stat file. "+
				"Load monitor will be disabled.",
			logObject,
		)
	} else {
		log.S.Debugw("Load monitor initialized", logObject)
	}

	log.S.Debugw("Application state initialized", logObject)
	return nil
}

func onShutdown() {
	logObject := log.L{Event: log.LogEventShutdown}

	if state.AppState.Fetcher != nil {
		log.S.Debugw("Shutting down Fetcher", logObject)
		state.AppState.Fetcher.Close()
		log.S.Debugw("Fetcher shutdown complete", logObject)
	}

	if state.AppState.MongoClient != nil {
		log.S.Debugw("Shutting down MongoDB client", logObject)
		err := state.AppState.MongoClient.Close()
		if err != nil {
			logObject.Error = err
			log.S.Debugw("Error in MongoDB client shutdown", logObject)
		} else {
			log.S.Debugw("MongoDB client shutdown complete", logObject)
		}
	}

	if state.AppState.ClickHouseClient != nil {
		log.S.Debugw("Shutting down ClickHouse client", logObject)
		state.AppState.ClickHouseClient.Close()
		log.S.Debugw("ClickHouse client shutdown complete", logObject)
	}
}

func Launch() {
	logObject := log.L{
		Event: log.LogEventStartup,
	}

	// debug or release
	gin.SetMode(config.AppConfig.Server.Mode)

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

	if config.AppConfig.EnablePprof {
		pprof.Register(r)
	}
	if config.AppConfig.EnableDocs {
		v1docs.SwaggerInfo.Version = config.AppConfig.Version
		r.GET("/swagger/*any", ginswagger.WrapHandler(swaggerfiles.Handler))
		r.GET("/docs", func(c *gin.Context) {
			c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
		})
		log.S.Debugw("Added /docs endpoint", logObject)
	}

	// disable trusted proxy warning
	if err := r.SetTrustedProxies(nil); err != nil {
		logObject.Error = err
		log.S.Fatalw(
			"Failed to configure trusted proxies settings",
			logObject,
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
		config.AppConfig.Server.Host,
		config.AppConfig.Server.Port,
	))
	// configure max connections
	if config.AppConfig.Server.MaxConnections > 0 {
		listener = netutil.LimitListener(
			listener,
			int(config.AppConfig.Server.MaxConnections),
		)
	}
	defer listener.Close()

	logObject.Event = log.LogEventServerRunning

	if err != nil {
		logObject.Error = err
		log.S.Fatalw(
			"Failed to create listener",
			logObject,
		)
	}

	// perform startup logic
	err = onStartup(ctx)

	if err == nil {
		// server runs in a goroutine
		go func() {
			if err := srv.Serve(listener); err != nil &&
				err != http.ErrServerClosed {
				logObject.Error = err
				log.S.Fatalw(
					"An error occurred, cannot listen for requests anymore",
					logObject,
				)
			}
		}()

		// listen for the interrupt signal
		<-ctx.Done()

		logObject.Event = log.LogEventShutdown

		// restore default behavior on the interrupt signal and notify user of shutdown
		cancel()
		log.S.Infow(
			"Shutting down gracefully, press Ctrl+C to force",
			logObject,
		)
		ctx, cancel = context.WithTimeout(
			context.Background(),
			time.Duration(config.AppConfig.Server.ShutdownTimeout)*time.Second,
		)
		defer cancel()
	}
	// perform shutdown logic
	if err := srv.Shutdown(ctx); err != nil {
		log.S.Errorw(
			"Server forced to shutdown",
			logObject,
		)
	}
}
