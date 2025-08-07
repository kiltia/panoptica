// Package middleware contains common middlewares.
package middleware

import (
	"crawler/internal/scraper/config"
	"crawler/internal/scraper/state"
	"crawler/pkg/models"
	"crawler/pkg/urls/urlparse"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.uber.org/zap"
)

func MetadataMiddleware(cfg *config.MetadataConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		resp, ok := c.Get("resp")
		if !ok {
			c.Next()
			return
		}
		if resp, ok := resp.(*models.ScrapeResponse); ok {
			if !resp.Cache.IsFromCache {
				saveURLMetadata(c, resp, cfg)
				if _, err := urlparse.Parse(resp.OriginalUrl); err == nil {
					saveDomainMetadata(c, resp, cfg)
				}

			}
		}
	}
}

func saveURLMetadata(
	c *gin.Context,
	resp *models.ScrapeResponse,
	cfg *config.MetadataConfig,
) {
	tracer := otel.Tracer("middleware")
	_, span := tracer.Start(c.Request.Context(), "saveURLMetadata")
	defer span.End()

	switch cfg.Output {
	case "logs":
		zap.S().Infow("URL metadata", "metadata", resp.ToUrlMetadata())
	case "clickhouse":
		state.AppState.ClickHouseClient.Push(c, resp.ToUrlMetadata())
	}
}

func saveDomainMetadata(
	c *gin.Context,
	resp *models.ScrapeResponse,
	cfg *config.MetadataConfig,
) {
	tracer := otel.Tracer("middleware")
	_, span := tracer.Start(c.Request.Context(), "saveDomainMetadata")
	defer span.End()

	switch cfg.Output {
	case "logs":
		zap.S().Infow("Domain metadata", "metadata", resp.ToDomainMetadata())
	case "clickhouse":
		state.AppState.ClickHouseClient.Push(c, resp.ToDomainMetadata())
	}
}
