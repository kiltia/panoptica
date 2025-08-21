package server

import (
	stderrors "errors"
	"fmt"
	"net/http"
	"reflect"

	"crawler/internal/cache"
	"crawler/pkg/config"
	"crawler/pkg/errors"
	"crawler/pkg/models"

	"github.com/gin-gonic/gin"
	"github.com/loopfz/gadgeto/tonic"
	"github.com/wI2L/fizz"
	"github.com/wI2L/fizz/openapi"
	"go.uber.org/zap"
)

func ErrorHook(c *gin.Context, e error) (int, any) {
	zap.S().Error(e)
	var be tonic.BindError
	if stderrors.As(e, &be) {
		return http.StatusBadRequest, map[string]any{
			"error": errors.New(
				errors.ErrorTypeBadRequest,
				e.Error(),
				errors.WithErrorCode(errors.ErrorCodeValidationError),
			),
		}
	} else if cerr, ok := e.(*errors.CrawlerError); ok {
		status, present := errors.ErrorTypeToStatusCode[cerr.Type]
		if !present {
			status = http.StatusInternalServerError
		}
		return status, models.ExecutorResponse{
			Error: cerr,
		}
	}
	// return as 500 by default
	return http.StatusInternalServerError, map[string]any{
		"error": errors.New(errors.ErrorTypeUnexpected, e.Error()),
	}
}

// Create a new [fizz.Fizz] instance from the given [gin.Engine].
func NewFizzEngine(cfg *config.ServerConfig) *fizz.Fizz {
	// debug or release
	gin.SetMode(cfg.Mode)

	// the hook that will intercept and handle all API errors
	tonic.SetErrorHook(ErrorHook)

	e := gin.New()

	// disable trusted proxy warning
	if err := e.SetTrustedProxies(nil); err != nil {
		zap.S().Fatal(
			"Failed to configure trusted proxies settings",
		)
	}

	f := fizz.NewFromEngine(e)
	gen := f.Generator()
	overrides(gen)

	gen.SetServers([]*openapi.Server{
		{
			Description: "Local deployment",
			URL:         fmt.Sprintf("http://localhost:%d", cfg.Port),
		},
	})

	return f
}

func overrides(gen *openapi.Generator) {
	// NOTE(evgenymng): This is a workaround for the issue with Fizz
	// not being able to generate a valid type name for the generic type
	// (it stuffs it with \[ and \] and breaks the OpenAPI spec).
	if err := gen.OverrideTypeName(
		reflect.TypeOf(&cache.CacheEntry[cache.CachedWebpage]{}),
		"ModelsCacheEntry_ModelsCachedWebpage",
	); err != nil {
		zap.S().Fatal(
			"Failed to override type name for CacheEntry[CachedWebpage]",
			zap.Error(err),
		)
	}
	if err := gen.OverrideDataType(reflect.TypeOf(&models.LogLevelInput{}), "string", "string"); err != nil {
		zap.S().Fatal(
			"Failed to override data type for LogLevelInput",
			zap.Error(err),
		)
	}
	if err := gen.OverrideDataType(reflect.TypeOf(&models.DurationInput{}), "string", "string"); err != nil {
		zap.S().Fatal(
			"Failed to override data type for DurationInput",
			zap.Error(err),
		)
	}
}
