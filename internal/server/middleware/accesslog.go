package middleware

import (
	"time"

	"crawler/internal"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Middleware to log every processed request.
func AccessLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/ping" {
			c.Next()
			return
		}

		// access log
		startTime := time.Now()
		query := c.Request.URL.Query()
		fields := []any{
			"request_path", c.Request.URL.Path,
			"request_params", query,
			"request_host", c.Request.URL.Hostname(),
			"url", query.Get("url"),
			"trace_id", c.Request.Header.Get(internal.TRACE_ID_HEADER),
		}

		c.Next()

		status := c.Writer.Status()
		fields = append(fields, "status_code", status)
		if status >= 400 {
			fields = append(fields, "exc_info", true)
		}

		if metaInfo, ok := c.Get("meta"); ok {
			fields = append(fields, "meta", metaInfo)
		}
		if errorInfo, ok := c.Get("error"); ok {
			fields = append(fields, "error", errorInfo)
		}
		fields = append(fields, "process_time", time.Since(startTime).Seconds())

		zap.S().Infow("HTTP access result", fields...)
	}
}
