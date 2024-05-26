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
	log "github.com/sirupsen/logrus"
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

	// Disable trusted proxy warning.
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
			log.WithError(err).Fatalln(
				"An error occurred, cannot listen for requests anymore",
			)
		}
	}()

	// listen for the interrupt signal
	<-ctx.Done()

	// restore default behavior on the interrupt signal and notify user of shutdown
	stop()
	log.WithField("timeout", config.AppConfig.Server.ShutdownTimeout).
		Infoln("Shutting down gracefully, press Ctrl+C to force")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(config.AppConfig.Server.ShutdownTimeout)*time.Second,
	)
	defer cancel()

	crawler.Shutdown()
	cache.Shutdown()

	if err := srv.Shutdown(ctx); err != nil {
		log.WithError(err).Errorln("Server forced to shutdown")
	}
}
