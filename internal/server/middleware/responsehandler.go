package middleware

import (
	"fmt"
	"net/http"

	"crawler/internal/config"
	"crawler/internal/errors"
	"crawler/internal/log"
	"crawler/internal/server/dto"
	"crawler/internal/state"

	"github.com/gin-gonic/gin"
)

// Middleware to perform custom response-handling logic,
// which includes error-handling and uniform responses, whenever
// error happens.
//
// It also logs/[writes to the DB] URL-specific and domain-specific
// metadata for the external tools to pick up and store to then analyze.
// It does this, when a request to the /parse endpoint is sent.
//
// Use [gin.Context.Error] to register a new error during
// the request processing.
func ResponseHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		logObject := log.L{
			Event:   log.LogEventProcessingResponse,
			TraceId: c.GetString("trace_id"),
		}
		if c.Errors != nil {
			for _, err := range c.Errors {
				logObject.Error = err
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
						respondWithError(c, cerr)
						return
					case dto.TableResponse:
						resp.Error = cerr
						respondWithError(c, cerr)
						return
					}

					if cerr.Type == errors.ErrorTypeUnexpected {
						respond(c, http.StatusInternalServerError, gin.H{
							"error": cerr,
						})
					} else {
						respond(c, http.StatusOK, gin.H{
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
					respond(c, http.StatusUnauthorized, gin.H{
						"error": "API key is invalid or not supplied",
					})

				case "server_limit_reached":
					log.S.Errorw(
						"The server's limit of concurrent connections has been reached",
						logObject,
					)
					respond(c, http.StatusTooManyRequests, gin.H{
						"api_key":                 c.Value("api_key"),
						"max_connections":         config.AppConfig.Server.MaxConnections,
						"max_requests":            config.AppConfig.Server.MaxRequests,
						"max_concurrent_requests": config.AppConfig.Server.MaxConcurrentRequests,
						"error":                   "The server's limit of concurrent requests has been reached",
					})

				default:
					log.S.Errorw("Unexpected error", logObject)
					respond(c, http.StatusInternalServerError, gin.H{
						"error": fmt.Sprintf(
							"Unexpected error: %v",
							err,
						),
					})
				}
			}
		} else {
			status := http.StatusOK
			if s, ok := c.Get("status"); ok {
				status = s.(int)
			}
			respond(c, status, c.Value("resp"))
		}
	}
}

func respondWithError(c *gin.Context, cerr *errors.CrawlerError) {
	resp := c.Value("resp")
	if cerr.Type == errors.ErrorTypeUnexpected {
		respond(c, http.StatusInternalServerError, resp)
	} else {
		respond(c, http.StatusOK, resp)
	}
}

func respond(c *gin.Context, status int, obj any) {
	if c.Request.URL.Path == "/parse" {
		resp := c.Value("resp").(dto.FullParseResponse)
		if config.AppConfig.Metadata.Type == "logs" {
			logObject := log.L{
				Event:   log.LogEventUrlMetadata,
				TraceId: c.GetString("trace_id"),
				Extra:   []any{"data", resp.ToUrlMetadata()},
			}
			log.S.Infow("URL metadata", logObject)

			logObject.Event = log.LogEventDomainMetadata
			logObject.Extra = []any{"data", resp.ToDomainMetadata()}
			log.S.Infow("Domain metadata", logObject)
		} else if config.AppConfig.Metadata.Type == "clickhouse" {
			state.AppState.ClickHouseClient.Push(c, resp.ToUrlMetadata())
			state.AppState.ClickHouseClient.Push(c, resp.ToDomainMetadata())
		}
	}

	c.JSON(status, obj)
}
