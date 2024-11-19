package middleware

import (
	"fmt"
	"net/http"
	"net/url"

	"crawler/internal/config"
	"crawler/internal/errors"
	"crawler/internal/log"
	"crawler/internal/server/dto/parse"
	"crawler/internal/server/dto/table"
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

		l := log.L().
			Tag(log.TagProcessingResponse).
			TraceId(c.GetString("trace_id"))
		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				l = l.Error(err)
				if err.Type == gin.ErrorTypeBind {
					log.S.Error("Request parameter binding error", l)
					c.JSON(http.StatusUnprocessableEntity, gin.H{
						"error": fmt.Sprintf(
							"Request parameter binding error: %v",
							err,
						),
					})
					return
				}

				if cerr, ok := err.Err.(*errors.CrawlerError); ok {
					log.S.Warn("Crawler error", l)

					switch resp := c.Value("resp").(type) {
					case parse.ParseResponse:
						resp.Error = cerr
						respondWithError(c, resp, cerr)
						return
					case table.TableResponse:
						resp.Error = cerr
						respondWithError(c, resp, cerr)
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
					log.S.Error("API key is invalid or not supplied", l)
					respond(c, http.StatusUnauthorized, gin.H{
						"error": "API key is invalid or not supplied",
					})

				case "server_limit_reached":
					log.S.Error(
						"The server's limit of concurrent connections has been reached",
						l,
					)
					respond(c, http.StatusTooManyRequests, gin.H{
						"api_key":               c.Value("api_key"),
						"max_parallel_requests": config.C.Server.MaxParallelRequests,
						"request_queue_size":    config.C.Server.RequestQueueSize,
						"error":                 "The server's limit of concurrent requests has been reached",
					})

				default:
					log.S.Error("Unexpected error", l)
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

func respondWithError(c *gin.Context, resp any, cerr *errors.CrawlerError) {
	if cerr.Type == errors.ErrorTypeUnexpected {
		respond(c, http.StatusInternalServerError, resp)
	} else {
		respond(c, http.StatusOK, resp)
	}
}

func respond(c *gin.Context, status int, obj any) {
	if c.Request.URL.Path == "/parse" {
		if resp, ok := obj.(parse.ParseResponse); ok {
			if !resp.Cache.IsFromCache {
				saveUrlMetadata(c, resp)
				if orig, err := url.Parse(resp.OriginalUrl); err == nil {
					if len(orig.Path) == 0 || orig.Path == "/" {
						saveDomainMetadata(c, resp)
					}
				}
			}
		}
	}

	c.JSON(status, obj)
}

func saveUrlMetadata(c *gin.Context, resp parse.ParseResponse) {
	if config.C.Metadata.Output == "logs" {
		l := log.L().
			Tag(log.TagUrlMetadata).
			TraceId(c.GetString("trace_id")).
			Add("data", resp.ToUrlMetadata())
		log.S.Info("URL metadata", l)
	} else if config.C.Metadata.Output == "clickhouse" {
		state.AppState.ClickHouseClient.Push(c, resp.ToUrlMetadata())
	}
}

func saveDomainMetadata(c *gin.Context, resp parse.ParseResponse) {
	if config.C.Metadata.Output == "logs" {
		l := log.L().
			Tag(log.TagDomainMetadata).
			TraceId(c.GetString("trace_id")).
			Add("data", resp.ToDomainMetadata())
		log.S.Info("Domain metadata", l)
	} else if config.C.Metadata.Output == "clickhouse" {
		state.AppState.ClickHouseClient.Push(c, resp.ToDomainMetadata())
	}
}
