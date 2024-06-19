package middleware

import (
	"time"

	"crawler/internal/logging"

	"github.com/gin-gonic/gin"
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
		logObject := logging.LogObject{
			Event:   "processing_request",
			Url:     query.Get("url"),
			TraceId: c.GetString("traceId"),
		}
		fields := []any{
			"request_path", c.Request.URL.Path,
			"request_params", query,
			"request_host", c.Request.URL.Hostname(),
		}
		logging.Log(
			"info",
			"Got HTTP request",
			logObject.WithExtraFields(fields...),
		)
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
			logObject.Error = errorInfo.(error)
		}
		logObject.Event = "response"
		fields = append(fields, "process_time", time.Since(startTime).Seconds())
		logging.Log(
			"info",
			"Got HTTP request",
			logObject.WithExtraFields(fields...),
		)
	}
}
