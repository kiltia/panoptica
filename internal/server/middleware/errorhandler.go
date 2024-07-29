package middleware

import (
	"fmt"
	"net/http"

	"crawler/internal/config"
	"crawler/internal/errors"
	"crawler/internal/log"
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
			logObject := log.L{
				Event:   log.LogEventProcessingError,
				TraceId: c.GetString("trace_id"),
				Error:   err,
			}
			if err.Type == gin.ErrorTypeBind {
				log.S.Errorw(
					"Request parameter binding error",
					logObject,
				)
				c.JSON(http.StatusUnprocessableEntity, gin.H{
					"error": fmt.Sprintf(
						"Request parameter binding error: %v",
						err,
					),
				})
				return
			}

			if cerr, ok := err.Err.(*errors.CrawlerError); ok {
				log.S.Warnw("Crawler error", logObject)

				switch resp := c.Value("resp").(type) {
				case dto.FullParseResponse:
					resp.Error = cerr
					respWithError(c, resp, cerr)
					return
				case dto.TableResponse:
					resp.Error = cerr
					respWithError(c, resp, cerr)
					return
				}

				if cerr.Type == errors.ErrorTypeUnexpected {
					c.JSON(http.StatusInternalServerError, gin.H{
						"error": cerr,
					})
				} else {
					c.JSON(http.StatusOK, gin.H{
						"error": cerr,
					})
				}
				return
			}

			switch err.Error() {
			case "unauthorized":
				log.S.Errorw(
					"API key is invalid or not supplied",
					logObject,
				)
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "API key is invalid or not supplied",
				})

			case "server_limit_reached":
				log.S.Errorw(
					"The server's limit of concurrent connections has been reached",
					logObject,
				)
				c.JSON(http.StatusTooManyRequests, gin.H{
					"api_key":                 c.Value("api_key"),
					"max_connections":         config.AppConfig.Server.MaxConnections,
					"max_requests":            config.AppConfig.Server.MaxRequests,
					"max_concurrent_requests": config.AppConfig.Server.MaxConcurrentRequests,
					"error":                   "The server's limit of concurrent requests has been reached",
				})

			default:
				log.S.Errorw("Unexpected error", logObject)
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": fmt.Sprintf(
						"Unexpected error: %v",
						err,
					),
				})
			}
		}
	}
}

func respWithError(c *gin.Context, resp any, cerr *errors.CrawlerError) {
	if cerr.Type == errors.ErrorTypeUnexpected {
		c.JSON(http.StatusInternalServerError, resp)
	} else {
		c.JSON(http.StatusOK, resp)
	}
}
