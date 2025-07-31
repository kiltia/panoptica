package middleware

import (
	pubconfig "crawler/pkg/config"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func OTelMiddleware(cfg *pubconfig.OTelConfig) gin.HandlerFunc {
	// NOTE(evgenymng): Uses global MeterProvider and TracerProvider.
	// See telemetry.InitOTel for initialization logic.
	return otelgin.Middleware(cfg.ServiceName)
}
