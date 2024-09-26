package middleware

import (
	"fmt"

	"crawler/internal/config"

	"github.com/gin-gonic/gin"
)

// Middleware limits the number of requests to the server based
// on the parameters set in the config. It performs as much requests
// as it can in parallel. Other get enqueued. If more requests
// are coming, they are simply cancelled with Too Many Requests.
func ServerLimitMiddleware() gin.HandlerFunc {
	// static state
	parallel := make(
		chan struct{},
		config.AppConfig.Server.MaxParallelRequests,
	)
	all := make(
		chan struct{},
		config.AppConfig.Server.MaxParallelRequests+
			config.AppConfig.Server.RequestQueueSize,
	)

	return func(c *gin.Context) {
		if c.Request.URL.Path == "/ping" {
			c.Next()
			return
		}

		select {
		case <-c.Done():
			c.Abort()
		case all <- struct{}{}:
			select {
			case <-c.Done():
				c.Abort()
			case parallel <- struct{}{}:
				c.Next()
				<-parallel
			}
			<-all
		default:
			_ = c.Error(fmt.Errorf("server_limit_reached"))
			c.Abort()
		}
	}
}
