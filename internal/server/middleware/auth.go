package middleware

import (
	"fmt"

	"crawler/internal/config"
	"crawler/internal/util"

	"github.com/gin-gonic/gin"
)

// Middleware to perform access control.
func AuthMiddleware(allowUri []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if len(config.AppConfig.ApiKeys) == 0 ||
			util.Contains(allowUri, c.Request.URL.Path) {
			c.Next()
			return
		}

		// TODO(sokunkov): It's better to get the API key from the request header
		key := c.Query("api_key")
		if !util.Contains(config.AppConfig.ApiKeys, key) {
			_ = c.Error(fmt.Errorf("unauthorized"))
			c.Abort()
			return
		}

		c.Next()
	}
}
