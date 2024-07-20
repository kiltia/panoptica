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
	semaphore := make(chan bool, config.AppConfig.Server.MaxRequests)
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/ping" {
			c.Next()
			return
		}

		select {
		case semaphore <- true:
			c.Next()
			<-semaphore
		default:
			_ = c.Error(fmt.Errorf("server_limit_reached"))
			c.Abort()
		}
	}
}

// NOTE(evgenymng): currently not used.
func ClientLimitMiddleware() gin.HandlerFunc {
	semaphores := map[string]chan bool{}

	return func(c *gin.Context) {
		apiKey := c.Value("api_key")
		if apiKey == nil {
			// endpoint not protected by auth
			c.Next()
			return
		}

		apiKeyStr := apiKey.(string)
		if _, ok := semaphores[apiKeyStr]; !ok {
			// buffered channel with [MaxRequests] elements
			semaphores[apiKeyStr] = make(
				chan bool,
				config.AppConfig.Server.MaxRequests,
			)
		}
		semaphore := semaphores[apiKeyStr]

		select {
		case semaphore <- true:
			c.Next()
			<-semaphore
		default:
			_ = c.Error(fmt.Errorf("client_limit_reached"))
			c.Abort()
			return
		}
	}
}
