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
	"crawler/internal/crawler"
	"crawler/internal/middleware"
	"crawler/internal/server/routes"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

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
		middleware.AccessLogMiddleware,
		gzip.Gzip(gzip.DefaultCompression),
	)

	routes := map[string][]RouteInfo{
		"GET": {
			{
				"/parse",
				routes.GetParse,
			},
			{
				"/ping",
				routes.GetPing,
			},
			{
				"/version",
				routes.GetVersion,
			},
			{
				"/delay",
				routes.GetDelay,
			},
		},
	}
	AttachRoutes(r, routes)

	// disable trusted proxy warning
	r.SetTrustedProxies(nil)

	srv := &http.Server{
		Addr: fmt.Sprintf(
			"%s:%d",
			config.AppConfig.Server.Host,
			config.AppConfig.Server.Port,
		),
		Handler: r,
	}

	// TODO(evgenymng): other setups
	cache.Startup()
	crawler.Startup()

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

	crawler.Shutdown()
	cache.Shutdown()

	if err := srv.Shutdown(ctx); err != nil {
		zap.S().Errorw("Server forced to shutdown", "err", err)
	}
}
