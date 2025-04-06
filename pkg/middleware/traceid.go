package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TraceIdMiddleware(traceIdHeaders []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		traceId := ""
		for _, header := range traceIdHeaders {
			traceId = c.Request.Header.Get(header)
			if traceId != "" {
				break
			}
		}
		if traceId == "" {
			newTraceId, _ := uuid.NewRandom()
			traceId = newTraceId.String()
		}
		c.Set("trace_id", traceId)
		c.Next()
	}
}
