// Package middleware contains common middlewares.
package middleware

import (
	"fmt"
	"net/http"

	// NOTE(evgenymng): have to rely on the internal package before this
	// middleware is rewritten.
	"crawler/pkg/config"
	"crawler/pkg/errors"
	"crawler/pkg/models"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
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

func handleScraperError(c *gin.Context, cerr *errors.ScraperError) {
	zap.S().Debugw("Handling crawler error", "error", cerr)

	switch resp := c.Value("resp").(type) {
	case models.ScrapeResponse:
		resp.Error = cerr
		respondWithError(c, resp, cerr)
		return
	case models.TableResponse:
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
}

func handleGinError(c *gin.Context, cfg config.ServerConfig, err *gin.Error) {
	switch err.Error() {
	case "unauthorized":
		zap.S().Error("API key is invalid or not supplied")
		respond(c, http.StatusUnauthorized, gin.H{
			"error": "API key is invalid or not supplied",
		})

	case "server_limit_reached":
		zap.S().Error(
			"The server's limit of concurrent connections has been reached",
		)
		respond(c, http.StatusTooManyRequests, gin.H{
			"api_key":               c.Value("api_key"),
			"max_parallel_requests": cfg.MaxParallelRequests,
			"request_queue_size":    cfg.RequestQueueSize,
			"error":                 "The server's limit of concurrent requests has been reached",
		})

	default:
		zap.S().Errorw("Unexpected error", "error", err)
		respond(c, http.StatusInternalServerError, gin.H{
			"reason": fmt.Sprintf(
				"Unexpected error: %v",
				err,
			),
		})
	}
}

func handleError(c *gin.Context, cfg config.ServerConfig, err *gin.Error) {
	if err.Type == gin.ErrorTypeBind {
		zap.S().Error("Request parameter binding error")
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": fmt.Sprintf(
				"Request parameter binding error: %v",
				err,
			),
		})
		return
	}

	if cerr, ok := err.Err.(*errors.ScraperError); ok {
		handleScraperError(c, cerr)
		return
	}

	handleGinError(c, cfg, err)
}

func ResponseHandler(cfg config.ServerConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			status := http.StatusOK
			if s, ok := c.Get("status"); ok {
				status = s.(int)
			}
			respond(c, status, c.Value("resp"))
		}

		for _, err := range c.Errors {
			handleError(c, cfg, err)
		}
	}
}

func respondWithError(c *gin.Context, resp any, cerr *errors.ScraperError) {
	if cerr.Type == errors.ErrorTypeUnexpected {
		respond(c, http.StatusInternalServerError, resp)
	} else {
		respond(c, http.StatusOK, resp)
	}
}

func respond(c *gin.Context, status int, obj any) {
	// if c.Request.URL.Path == "/parse" {
	// 	if resp, ok := obj.(parse.ParseResponse); ok {
	// 		if !resp.Cache.IsFromCache {
	// 			saveUrlMetadata(c, resp)
	// 			if orig, err := url.Parse(resp.OriginalUrl); err == nil {
	// 				if len(orig.Path) == 0 || orig.Path == "/" {
	// 					saveDomainMetadata(c, resp)
	// 				}
	// 			}
	// 		}
	// 	}
	// }

	c.JSON(status, obj)
}

// TODO(evgenymng): move to another middleware
//
// func saveUrlMetadata(c *gin.Context, resp parse.ParseResponse) {
// 	if config.C.Metadata.Output == "logs" {
// 		zap.S().Info("URL metadata")
// 	} else if config.C.Metadata.Output == "clickhouse" {
// 		state.AppState.ClickHouseClient.Push(c, resp.ToUrlMetadata())
// 	}
// }
//
// func saveDomainMetadata(c *gin.Context, resp parse.ParseResponse) {
// 	if config.C.Metadata.Output == "logs" {
// 		zap.S().Info("Domain metadata")
// 	} else if config.C.Metadata.Output == "clickhouse" {
// 		state.AppState.ClickHouseClient.Push(c, resp.ToDomainMetadata())
// 	}
// }
