// Package server contains common server logic.
package server

import (
	"context"
	"fmt"
	"net/http"

	"crawler/pkg/config"

	"crawler/pkg/server/handlers"

	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"github.com/loopfz/gadgeto/tonic"
	"github.com/wI2L/fizz"
	"go.uber.org/zap"
)

func Serve(
	ctx context.Context,
	f *fizz.Fizz,
	cfg *config.Config,
	register func(*fizz.Fizz),
) {
	registerCommonHandlers(f, cfg, ctx)
	register(f)

	// create new server
	srv := &http.Server{
		Handler: f,
		Addr: fmt.Sprintf(
			"%s:%d",
			cfg.Server.Host,
			cfg.Server.Port,
		),
	}

	zap.S().Info(fmt.Sprintf(
		"Server is running on %s:%d",
		cfg.Server.Host,
		cfg.Server.Port,
	))

	go func() {
		<-ctx.Done()

		if err := srv.Shutdown(context.Background()); err != nil {
			zap.S().Fatal(
				"Failed to stop the server",
			)
		} else {
			zap.S().Info(
				"Server is stopped",
			)
		}
	}()

	// server runs in a goroutine
	if err := srv.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		zap.S().Fatal(
			"An error occurred, cannot listen for requests anymore",
		)
	}
}

type MessageMetadata struct {
	Domain string `json:"domain"`
}

type JsonString string

func (js *JsonString) UnmarshalJSON(b []byte) error {
	*js = JsonString(b)
	return nil
}

func registerCommonHandlers(
	f *fizz.Fizz,
	cfg *config.Config,
	ctx context.Context,
) {
	if cfg.Server.EnablePprof {
		pprofGrp := f.Engine().Group("")
		pprof.Register(pprofGrp)
	}
	if cfg.Server.EnableDocs {
		registerDocRoutes(f, cfg)
	}

	grp := f.Group("", "", "")
	{
		grp.GET(
			"/log",
			[]fizz.OperationOption{
				fizz.Summary("Change the log level"),
				fizz.Description(
					"Temporarily set the log level to the given value",
				),
			},
			tonic.Handler(func(c *gin.Context) {
				// NOTE(evgenymng): What a mess, why does it need the global context...
				// Can't we just use gin's context, which is already available?
				handlers.LogHandler(cfg, ctx)
			}, 200),
		)
		grp.GET(
			"/ping",
			[]fizz.OperationOption{
				fizz.Summary("Ping the service"),
			},
			tonic.Handler(handlers.GetPing, 200),
		)
		grp.GET(
			"/version",
			[]fizz.OperationOption{
				fizz.Summary("Get the service version"),
				fizz.Description(
					"Get the value from the `RELEASE` environment variable",
				),
			},
			tonic.Handler(handlers.GetVersion, 200),
		)
	}
}
