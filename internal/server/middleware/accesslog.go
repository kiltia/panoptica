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
		l := log.L().Tag(log.TagRequest).TraceId(c.GetString("trace_id")).
			Add("url", query.Get("url")).
			Add("request_path", c.Request.URL.Path).
			Add("request_params", query).
			Add("request_host", c.Request.URL.Hostname())
		log.S.Info("Got HTTP request", l)
		c.Next()

		status := c.Writer.Status()
		l = l.Tag(log.TagResponse).Add("status_code", status)
		if metaInfo, ok := c.Get("meta"); ok {
			l = l.Add("meta", metaInfo)
		}
		if errorInfo, ok := c.Get("error"); ok {
			l = l.Error(errorInfo.(error))
		}
		l = l.Add("process_time", time.Since(startTime).Seconds())
		log.S.Info("Processed HTTP request", l)
	}
}
