package server

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"crawler/internal/config"
	"crawler/internal/fetcher"
	"crawler/internal/middleware"
	"crawler/internal/server/routes"
	"crawler/internal/state"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func onStartup() {
	zap.S().Debug("Initializing Fetcher")
	state.AppState.Fetcher = fetcher.New()
	zap.S().Debug("Fetcher initialization complete")
}

func onShutdown() {
	zap.S().Debug("Shutting down Fetcher")
	if err := state.AppState.Fetcher.Close(); err != nil {
		zap.S().
			Error("Failed to close the browser, trying to continue anyway", "err", err)
	}
	zap.S().Debug("Fetcher shutdown complete")
}

func Launch() {
	gin.SetMode(config.AppConfig.Server.Mode)

	// server will run using this context
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	// new gin server engine
	r := gin.New()
	r.Use(
		gzip.Gzip(gzip.DefaultCompression),
		middleware.ErrorHandler,
		middleware.AccessLogMiddleware,
	)

	// register handlers
	r.GET("/ping", routes.GetPing)
	r.GET("/version", routes.GetVersion)
	r.GET("/delay", routes.GetDelay)
	r.GET("/fetch", routes.GetFetch)

	// disable trusted proxy warning
	r.SetTrustedProxies(nil)

	// create new server
	srv := &http.Server{
		Addr: fmt.Sprintf(
			"%s:%d",
			config.AppConfig.Server.Host,
			config.AppConfig.Server.Port,
		),
		Handler: r,
	}

	onStartup()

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
	stop()
	zap.S().Infow(
		"Shutting down gracefully, press Ctrl+C to force",
		"timeout", config.AppConfig.Server.ShutdownTimeout,
	)
	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(config.AppConfig.Server.ShutdownTimeout)*time.Second,
	)
	defer cancel()

	onShutdown()

	if err := srv.Shutdown(ctx); err != nil {
		zap.S().Errorw("Server forced to shutdown", "err", err)
	}
}
