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

func Start(e *gin.Engine, ctx context.Context) {
	// debug or release
	gin.SetMode(config.C.Server.Mode)

	if config.C.Server.EnablePprof {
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
			config.C.Server.Host,
			config.C.Server.Port,
		),
	}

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
