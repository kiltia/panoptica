package server

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"crawler/internal"
	"crawler/internal/config"
	"crawler/internal/fetcher"
	"crawler/internal/fetcher/cache"
	"crawler/internal/logging"
	"crawler/internal/parser"
	"crawler/internal/server/middleware"
	"crawler/internal/server/routes"
	"crawler/internal/state"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func onStartup(ctx context.Context) error {
	logging.Logger.Debugw(
		"Initializing application state",
		"event", "startup",
	)

	logging.Logger.Debug("Initializing MongoDB client")
	var err error
	state.AppState.MongoClient, err = cache.New(ctx)
	if err != nil {
		return err
	}
	logging.Logger.Debug("MongoDB client initialized")

	logging.Logger.Debug("Initializing Fetcher")
	state.AppState.Fetcher = fetcher.New(ctx, state.AppState.MongoClient)
	logging.Logger.Debug("Fetcher initialized")

	logging.Logger.Debugw(
		"Initializing Parser",
		"event", "startup",
	)
	state.AppState.Parser = parser.New()
	logging.Logger.Debugw(
		"Parser initialized",
		"event", "startup",
	)

	logging.Logger.Debug("Application state initialized")
	return nil
}

func onShutdown() {
	if state.AppState.Fetcher != nil {
		logging.Logger.Debugw(
			"Shutting down Fetcher",
			"event", "shutdown",
		)
		state.AppState.Fetcher.Close()
		logging.Logger.Debugw(
			"Fetcher shutdown complete",
			"event", "shutdown",
		)
	}
	if state.AppState.MongoClient != nil {
		logging.Logger.Debugw(
			"Shutting down MongoDB client",
			"event", "shutdown",
		)
		err := state.AppState.MongoClient.Close()
		if err != nil {
			logging.Logger.Debugw(
				"Error in MongoDB client shutdown",
				"event", "shutdown",
				"error", err.Error(),
			)
		} else {
			logging.Logger.Debugw(
				"MongoDB client shutdown complete",
				"event", "shutdown",
			)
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
		logging.Logger.Fatalw(
			"Failed to configure trusted proxies settings",
			"event", "startup",
			"error", err.Error(),
		)
	}

	// create new server
	srv := &http.Server{
		Addr: fmt.Sprintf(
			"%s:%d",
			config.AppConfig.Server.Host,
			config.AppConfig.Server.Port,
		),
		Handler: r,
	}

	// perform startup logic
	err := onStartup(ctx)

	if err == nil {
		// server runs in a goroutine
		go func() {
			if err := srv.ListenAndServe(); err != nil &&
				err != http.ErrServerClosed {
				logging.Logger.Fatalw(
					"An error occurred, cannot listen for requests anymore",
					"event", "server_running",
					"error", err.Error(),
				)
			}
		}()

		// listen for the interrupt signal
		<-ctx.Done()

		// restore default behavior on the interrupt signal and notify user of shutdown
		cancel()
		logging.Logger.Infow(
			"Shutting down gracefully, press Ctrl+C to force",
			"event", "shutdown",
			"timeout", config.AppConfig.Server.ShutdownTimeout,
		)
		ctx, cancel = context.WithTimeout(
			context.Background(),
			time.Duration(config.AppConfig.Server.ShutdownTimeout)*time.Second,
		)
		defer cancel()
	}
	// perform shutdown logic
	onShutdown()
	if err := srv.Shutdown(ctx); err != nil {
		logging.Logger.Errorw(
			"Server forced to shutdown",
			"event", "shutdown",
			"error", err.Error(),
		)
	}
}
