package server

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"crawler/cmd/scraper/handlers"
	"crawler/internal/executor"
	"crawler/internal/executor/config"
	"crawler/pkg/log"

	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
)

func Launch(appState *internal.AppState) {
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
	if config.C.Server.EnablePprof {
		pprof.Register(r)
	}

	// register handlers
	v1 := r.Group("")
	{
		v1.GET("/parse", func(c *gin.Context) {
			handlers.GetParse(c)
		})
		v1.GET("/ping", func(c *gin.Context) {
			handlers.GetPing(c)
		})
	}

	// disable trusted proxy warning
	if err := r.SetTrustedProxies(nil); err != nil {
		log.S.Fatal(
			"Failed to configure trusted proxies settings",
		)
	}

	// create new server
	srv := &http.Server{
		Handler: r,
		Addr: fmt.Sprintf(
			"%s:%d",
			config.C.Server.Host,
			config.C.Server.Port,
		),
	}

	// server runs in a goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			log.S.Fatal(
				"An error occurred, cannot listen for requests anymore",
			)
		}
	}()

	// listen for the interrupt signal
	<-ctx.Done()

	log.S.Info(
		"Shutting down gracefully, press Ctrl+C to force",
	)

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		time.Duration(config.C.Server.ShutdownTimeout)*time.Second,
	)

	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.S.Fatal(
			"Error while shutting down the server",
		)
	}
}

type CrawlerRequest struct {
	Url string `json:"url"`
}

type MessageMetadata struct {
	Domain string `json:"domain"`
}

type JsonString string

func (js *JsonString) UnmarshalJSON(b []byte) error {
	*js = JsonString(b)
	return nil
}
