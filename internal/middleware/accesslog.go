package middleware

import (
	"time"

	"crawler/internal"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Middleware to log every processed request.
func AccessLogMiddleware(ctx *gin.Context) {
	if ctx.Request.URL.Path == "/ping" {
		ctx.Next()
		return
	}

	// access log
	startTime := time.Now()
	query := ctx.Request.URL.Query()
	fields := []any{
		"request_path", ctx.Request.URL.Path,
		"request_params", query,
		"request_host", ctx.Request.URL.Hostname(),
		"url", query.Get("url"),
		"trace_id", ctx.Request.Header.Get(internal.TRACE_ID_HEADER),
	}

	ctx.Next()

	status := ctx.Writer.Status()
	fields = append(fields, "status_code", status)
	if status >= 400 {
		fields = append(fields, "exc_info", true)
	}

	if metaInfo, ok := ctx.Get("meta"); ok {
		fields = append(fields, "meta", metaInfo)
	}
	if errorInfo, ok := ctx.Get("error"); ok {
		fields = append(fields, "error", errorInfo)
	}
	fields = append(fields, "process_time", time.Since(startTime).Seconds())

	zap.S().Infow("HTTP access result", fields...)
}
