package middleware

import (
	"time"

	"crawler/internal/log"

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
		logObject := log.L{
			Event:   log.LogEventRequest,
			Url:     query.Get("url"),
			TraceId: c.GetString("trace_id"),
		}
		logObject.Extra = []any{
			"request_path", c.Request.URL.Path,
			"request_params", query,
			"request_host", c.Request.URL.Hostname(),
		}
		log.S.Infow(
			"Got HTTP request",
			logObject,
		)
		c.Next()

		status := c.Writer.Status()
		logObject.Event = log.LogEventResponse
		logObject.Extra = append(logObject.Extra, "status_code", status)
		if status >= 400 {
			logObject.Extra = append(logObject.Extra, "exc_info", true)
		}
		if metaInfo, ok := c.Get("meta"); ok {
			logObject.Extra = append(logObject.Extra, "meta", metaInfo)
		}
		if errorInfo, ok := c.Get("error"); ok {
			logObject.Error = errorInfo.(error)
		}
		logObject.Extra = append(
			logObject.Extra,
			"process_time",
			time.Since(startTime).Seconds(),
		)
		log.S.Infow("Processed HTTP request", logObject)
	}
}
