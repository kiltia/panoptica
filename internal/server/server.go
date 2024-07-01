package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"crawler/internal"
	"crawler/internal/config"
	"crawler/internal/fetcher"
	"crawler/internal/fetcher/cache"
	"crawler/internal/log"
	"crawler/internal/parser"
	"crawler/internal/server/middleware"
	"crawler/internal/server/routes"
	"crawler/internal/state"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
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
			log.S.Debugw("Error in MongoDB client initializing", logObject)
			return err
		}
		log.S.Debugw("MongoDB client initialized", logObject)
	}

	log.S.Debugw("Initializing Fetcher", logObject)
	state.AppState.Fetcher = fetcher.New(ctx, state.AppState.MongoClient)
	log.S.Debugw("Fetcher initialized", logObject)

	log.S.Debugw("Initializing Parser", logObject)
	state.AppState.Parser = parser.New()
	log.S.Debugw("Parser initialized", logObject)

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
}

func Launch() {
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
		middleware.ErrorHandler(),
		middleware.TraceIdMiddleware([]string{internal.TRACE_ID_HEADER}),
		middleware.AccessLogMiddleware(),
		middleware.AuthMiddleware([]string{
			"/ping",
			"/version",
		}),
	)

	// register handlers
	r.GET("/ping", routes.GetPing)
	r.GET("/version", routes.GetVersion)
	r.GET("/delay", routes.GetDelay)
	r.GET("/parse", routes.GetParse)

	// disable trusted proxy warning
	if err := r.SetTrustedProxies(nil); err != nil {
		log.S.Fatalw(
			"Failed to configure trusted proxies settings",
			log.L{Event: log.LogEventStartup, Error: err},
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

	if err != nil {
		log.S.Fatalw(
			"Failed to create listener",
			log.L{Event: log.LogEventServerRunning, Error: err},
		)
	}
	// perform startup logic
	err = onStartup(ctx)

	if err == nil {
		// server runs in a goroutine
		go func() {
			if err := srv.Serve(listener); err != nil &&
				err != http.ErrServerClosed {
				log.S.Fatalw(
					"An error occurred, cannot listen for requests anymore",
					log.L{Event: log.LogEventServerRunning, Error: err},
				)
			}
		}()

		// listen for the interrupt signal
		<-ctx.Done()

		// restore default behavior on the interrupt signal and notify user of shutdown
		cancel()
		log.S.Infow(
			"Shutting down gracefully, press Ctrl+C to force",
			log.L{Event: log.LogEventShutdown},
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
			log.L{Event: log.LogEventShutdown},
		)
	}
}
