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
	logObject := logging.LogObject{Event: "startup"}
	logging.Log("debug", "Initializing application state", logObject)

	logging.Log("debug", "Initializing MongoDB client", logObject)
	var err error
	state.AppState.MongoClient, err = cache.New(ctx)
	if err != nil {
		logObject.Error = err
		logging.Log("debug", "Error in MongoDB client initializing", logObject)
		return err
	}
	logging.Log("debug", "MongoDB client initialized", logObject)

	logging.Log("debug", "Initializing Fetcher", logObject)
	state.AppState.Fetcher = fetcher.New(ctx, state.AppState.MongoClient)
	logging.Log("debug", "Fetcher initialized", logObject)

	logging.Log("debug", "Initializing Parser", logObject)
	state.AppState.Parser = parser.New()
	logging.Log("debug", "Parser initialized", logObject)

	logging.Log("debug", "Application state initialized", logObject)
	return nil
}

func onShutdown() {
	logObject := logging.LogObject{Event: "shutdown"}

	if state.AppState.Fetcher != nil {
		logging.Log("debug", "Shutting down Fetcher", logObject)
		state.AppState.Fetcher.Close()
		logging.Log("debug", "Fetcher shutdown complete", logObject)
	}

	if state.AppState.MongoClient != nil {
		logging.Log("debug", "Shutting down MongoDB client", logObject)
		err := state.AppState.MongoClient.Close()
		if err != nil {
			logObject.Error = err
			logging.Log("debug", "Error in MongoDB client shutdown", logObject)
		} else {
			logging.Log("debug", "MongoDB client shutdown complete", logObject)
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
		logging.Log(
			"fatal",
			"Failed to configure trusted proxies settings",
			logging.LogObject{Event: "startup", Error: err},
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
				logging.Log(
					"fatal",
					"An error occurred, cannot listen for requests anymore",
					logging.LogObject{Event: "server_running", Error: err},
				)
			}
		}()

		// listen for the interrupt signal
		<-ctx.Done()

		// restore default behavior on the interrupt signal and notify user of shutdown
		cancel()
		logging.Log(
			"info",
			"Shutting down gracefully, press Ctrl+C to force",
			logging.LogObject{Event: "shutdown"},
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
		logging.Log(
			"error",
			"Server forced to shutdown",
			logging.LogObject{Event: "shutdown"},
		)
	}
}
