package server

import (
	"fmt"

	"crawler/pkg/config"
	"crawler/pkg/errors"

	"github.com/gin-gonic/gin"
	"github.com/loopfz/gadgeto/tonic"
	"github.com/wI2L/fizz"
	"github.com/wI2L/fizz/openapi"
	"go.uber.org/zap"
)

// Create a new [fizz.Fizz] instance from the given [gin.Engine].
func NewFizzEngine(cfg *config.ServerConfig) *fizz.Fizz {
	// debug or release
	gin.SetMode(cfg.Mode)

	// the hook that will intercept and handle all API errors
	tonic.SetErrorHook(errors.ErrorHook)

	e := gin.New()

	// disable trusted proxy warning
	if err := e.SetTrustedProxies(nil); err != nil {
		zap.S().Fatal(
			"Failed to configure trusted proxies settings",
		)
	}

	f := fizz.NewFromEngine(e)
	gen := f.Generator()
	gen.SetServers([]*openapi.Server{
		{
			Description: "Local deployment",
			URL:         fmt.Sprintf("http://localhost:%d", cfg.Port),
		},
	})

	return f
}
