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
	"crawler/internal/middleware"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func Launch(config *config.Config) {
	gin.SetMode(config.Server.Mode)

	// server will run using this context
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	r := gin.New()
	r.Use(
		middleware.AccessLogMiddleware,
		gzip.Gzip(gzip.DefaultCompression),
	)

	// Disable trusted proxy warning.
	r.SetTrustedProxies(nil)

	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", config.Server.Host, config.Server.Port),
		Handler: r,
	}
    
    // TODO(evgenymng): other setups
    cache.Startup(config)

	// server runs in a goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.WithField("err", err).Fatalln(
				"An error occurred, cannot listen for requests anymore",
			)
		}
	}()

	// listen for the interrupt signal
	<-ctx.Done()

	// restore default behavior on the interrupt signal and notify user of shutdown
	stop()
	log.Infoln("Shutting down gracefully, press Ctrl+C to force")

    cache.Shutdown(config)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.WithField("err", err).Fatalln("Server forced to shutdown")
	}
}
