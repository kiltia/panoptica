package middleware

import (
	"net/http"

	"crawler/internal/errors"
	"crawler/internal/logging"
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
				logging.Logger.Errorw(
					"Request parameter binding error",
					"error", err.Error(),
					"event", "processing_request",
					"trace_id", c.GetString("traceId"),
				)
				c.JSON(http.StatusUnprocessableEntity, gin.H{
					"detail": "Request parameter binding error",
					"error":  err,
				})
				return
			}

			if cerr, ok := err.Err.(*errors.CrawlerError); ok {
				logging.Logger.Errorw(
					"Crawler fail",
					"error", cerr.Reason,
					"event", "processing_request",
					"trace_id", c.GetString("traceId"),
				)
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
				logging.Logger.Debugw(
					"API key is invalid or not supplied",
					"error", err.Error(),
					"event", "processing_request",
					"trace_id", c.GetString("traceId"),
				)
				c.JSON(http.StatusUnauthorized, gin.H{
					"detail": "API key is invalid or not supplied",
				})
				return
			}

			logging.Logger.Errorw(
				"Unexpected error",
				"error", err.Error(),
				"event", "processing_request",
				"trace_id", c.GetString("traceId"),
			)
			c.JSON(http.StatusInternalServerError, gin.H{
				"detail": "Unexpected error",
				"error":  err.Error(),
			})
		}
	}
}
