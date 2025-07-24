package server

import (
	"embed"
	"io/fs"
	"net/http"

	pubconfig "crawler/pkg/config"

	"github.com/wI2L/fizz"
	"github.com/wI2L/fizz/openapi"
	"go.uber.org/zap"
)

// Register routes for serving OpenAPI specification and Swagger UI.
func registerDocRoutes(f *fizz.Fizz, cfg *pubconfig.Config) {
	registerOpenAPI(f, cfg)
	registerSwaggerUI(f)

	if errs := f.Errors(); len(errs) > 0 {
		for _, err := range errs {
			zap.S().
				Errorw("Error while setting up API documentation", zap.Error(err))
		}
	}
}

func registerOpenAPI(f *fizz.Fizz, cfg *pubconfig.Config) {
	info := &openapi.Info{
		Title:       cfg.Docs.Title,
		Description: cfg.Docs.Description,
		Version:     cfg.Release,
	}
	f.GET("/openapi.json", nil, f.OpenAPI(info, "json"))
	f.GET("/openapi.yaml", nil, f.OpenAPI(info, "yaml"))
}

//go:embed swagger-ui-dist
var swaggerAssets embed.FS

func registerSwaggerUI(f *fizz.Fizz) {
	files, err := fs.Sub(swaggerAssets, "swagger-ui-dist")
	if err != nil {
		zap.S().
			Errorw("Error while serving Swagger UI", zap.Error(err))
		return
	}

	f.Engine().StaticFS("/docs", http.FS(files))
}
