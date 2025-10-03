// Package middleware contains custom middlewares used in the project.
package middleware

// import (
// 	"context"

// 	"crawler/internal/clickhouse"
// 	"crawler/pkg/scraper"
// 	"crawler/pkg/urls/urlparse"

// 	"github.com/gin-gonic/gin"
// 	"go.opentelemetry.io/otel"
// )

// type MetadataProvider interface {
// 	Push(c context.Context, rec scraper.Metadata)
// 	Close()
// }

// type NoopMetadataProvider struct{}

// func (d *NoopMetadataProvider) Push(c context.Context, rec scraper.Metadata) {}
// func (d *NoopMetadataProvider) Close()                                       {}

// var (
// 	_ MetadataProvider = (*clickhouse.ClickhouseClient)(nil)
// 	_ MetadataProvider = (*NoopMetadataProvider)(nil)
// )

// func MetadataMiddleware(provider MetadataProvider) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		c.Next()
// 		resp, ok := c.Get("resp")
// 		if !ok {
// 			c.Next()
// 			return
// 		}
// 		if resp, ok := resp.(*scraper.ScrapeResponse); ok {
// 			if !resp.Cache.IsFromCache {
// 				saveURLMetadata(c, resp, provider)
// 				if _, err := urlparse.Parse(resp.OriginalURL); err == nil {
// 					saveDomainMetadata(c, resp, provider)
// 				}

// 			}
// 		}
// 	}
// }

// func saveURLMetadata(
// 	c *gin.Context,
// 	resp *scraper.ScrapeResponse,
// 	provider MetadataProvider,
// ) {
// 	tracer := otel.Tracer("middleware")
// 	_, span := tracer.Start(c.Request.Context(), "saveURLMetadata")
// 	defer span.End()

// 	provider.Push(c, resp.ToURLMetadata())
// }

// func saveDomainMetadata(
// 	c *gin.Context,
// 	resp *scraper.ScrapeResponse,
// 	provider MetadataProvider,
// ) {
// 	tracer := otel.Tracer("middleware")
// 	_, span := tracer.Start(c.Request.Context(), "saveDomainMetadata")
// 	defer span.End()

// 	provider.Push(c, resp.ToDomainMetadata())
// }
