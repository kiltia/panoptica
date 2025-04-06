package server

import (
	"context"
	"fmt"
	"net/http"

	"crawler/pkg/config"
	"crawler/pkg/log"

	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
)

func Start(ctx context.Context, e *gin.Engine, cfg config.ServerConfig) {
	// debug or release
	gin.SetMode(cfg.Mode)

	if cfg.EnablePprof {
		pprof.Register(e)
	}

	// disable trusted proxy warning
	if err := e.SetTrustedProxies(nil); err != nil {
		log.S.Fatal(
			"Failed to configure trusted proxies settings",
		)
	}

	// create new server
	srv := &http.Server{
		Handler: e,
		Addr: fmt.Sprintf(
			"%s:%d",
			cfg.Host,
			cfg.Port,
		),
	}

	log.S.Info(fmt.Sprintf(
		"Server is running on %s:%d",
		cfg.Host,
		cfg.Port,
	))

	go func() {
		<-ctx.Done()

		if err := srv.Shutdown(context.Background()); err != nil {
			log.S.Fatal(
				"Failed to stop the server",
			)
		} else {
			log.S.Info(
				"Server is stopped",
			)
		}
	}()

	// server runs in a goroutine
	if err := srv.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.S.Fatal(
			"An error occurred, cannot listen for requests anymore",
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
