package server

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"crawler/internal/cache"
	"crawler/internal/config"
	"crawler/internal/fetcher"
	"crawler/internal/parser"
	"crawler/internal/server/middleware"
	"crawler/internal/server/routes"
	"crawler/internal/state"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func onStartup(ctx context.Context) error {
	zap.S().Debug("Initializing application state")

	zap.S().Debug("Initializing fetcher")
	state.AppState.Fetcher = fetcher.New(ctx)
	zap.S().Debug("Fetcher initialized")

	zap.S().Debug("Initializing parser")
	state.AppState.Parser = parser.New()
	zap.S().Debug("Parser initialized")

	zap.S().Debug("Initializing mongo client")
	mongClient, err := cache.New()
	if err != nil {
		zap.S().Fatalf("Error initializing mongo client: %s", err.Error())
		return err
	}
	zap.S().Debug("Mongo client initialized")
	state.AppState.MongoClient = mongClient
	zap.S().Debug("Application state initialized")
	return nil
}

func onShutdown() {
	if state.AppState.Fetcher != nil {
		zap.S().Debug("Shutting down Fetcher")
		state.AppState.Fetcher.Close()
		zap.S().Debug("Fetcher shutdown complete")
	}
	if state.AppState.MongoClient != nil {
		zap.S().Debug("Shutting down Mongo client")
		err := state.AppState.MongoClient.Disconnect()
		if err != nil {
			zap.S().Errorf("Error to shutdown Mongo client: %s", err.Error())
		} else {
			zap.S().Debug("Mongo client shutdown complete")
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
		middleware.AuthMiddleware([]string{
			"/ping",
			"/version",
		}),
		// middleware.AccessLogMiddleware(),
	)

	// register handlers
	r.GET("/ping", routes.GetPing)
	r.GET("/version", routes.GetVersion)
	r.GET("/delay", routes.GetDelay)
	r.GET("/parse", routes.GetParse)

	// disable trusted proxy warning
	if err := r.SetTrustedProxies(nil); err != nil {
		zap.S().Fatalw(
			"Failed to configure trusted proxies settings",
			"err", err,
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
				zap.S().Fatalw(
					"An error occurred, cannot listen for requests anymore",
					"err", err,
				)
			}
		}()

		// listen for the interrupt signal
		<-ctx.Done()

		// restore default behavior on the interrupt signal and notify user of shutdown
		cancel()
		zap.S().Infow(
			"Shutting down gracefully, press Ctrl+C to force",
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
		zap.S().Errorw("Server forced to shutdown", "err", err)
	}
}
