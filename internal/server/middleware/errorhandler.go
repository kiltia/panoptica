package middleware

import (
	"net/http"

	"crawler/internal/errors"
	"crawler/internal/server/dto"

	"github.com/gin-gonic/gin"
)

// Middleware to perform custom error-handling logic, and to
// return uniform responses, whenever error happens.
//
// Use [gin.Context.Error] to register a new error during
// the request processing.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		for _, err := range c.Errors {
			if err.Type == gin.ErrorTypeBind {
				c.JSON(http.StatusUnprocessableEntity, gin.H{
					"detail": "Request parameter binding error",
					"error":  err,
				})
				return
			}

			if cerr, ok := err.Err.(*errors.CrawlerError); ok {
				if resp, ok := c.Value("resp").(dto.CrawlerResponse); ok {
					resp.Error = cerr
					if cerr.Type == errors.ErrorTypeUnexpected {
						c.JSON(http.StatusInternalServerError, resp)
					} else {
						c.JSON(http.StatusOK, resp)
					}
					return
				}

				if cerr.Type == errors.ErrorTypeUnexpected {
					c.JSON(http.StatusInternalServerError, cerr)
				} else {
					c.JSON(http.StatusOK, cerr)
				}
				return
			}

			if err.Error() == "unauthorized" {
				c.JSON(http.StatusUnauthorized, gin.H{
					"detail": "API key is invalid or not supplied",
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"detail": "Unexpected error",
				"error":  err.Error(),
			})
		}
	}
}
