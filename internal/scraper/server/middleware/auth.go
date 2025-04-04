package middleware

import (
	"fmt"
	"regexp"

	"crawler/internal/scraper/config"
	"crawler/internal/scraper/util"

	"github.com/gin-gonic/gin"
)

// Middleware to perform access control.
func AuthMiddleware(allowUri []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		reqPath := []byte(c.Request.URL.Path)
		allow := util.Any(util.Map(allowUri, func(au string) bool {
			res, _ := regexp.Match(au, reqPath)
			return res
		}))
		if len(config.C.ApiKeys) == 0 || allow {
			c.Next()
			return
		}

		// TODO(sokunkov): It's better to get the API key from the request header
		key := c.Query("api_key")
		c.Set("api_key", key)
		if !util.Contains(config.C.ApiKeys, key) {
			_ = c.Error(fmt.Errorf("unauthorized"))
			c.Abort()
			return
		}

		c.Next()
	}
}
