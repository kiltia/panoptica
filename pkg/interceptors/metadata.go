// Package interceptors contains custom middlewares used in the project.
package interceptors

import (
	"context"
	"errors"

	"crawler/internal/clickhouse"
	"crawler/pkg/scraper"
	"crawler/pkg/urls/urlparse"

	"crawler/internal/scraper/config"

	"connectrpc.com/connect"
	"go.opentelemetry.io/otel"
)

type MetadataProvider interface {
	Push(c context.Context, rec scraper.Metadata)
	Close()
}

type NoopMetadataProvider struct{}

func (d *NoopMetadataProvider) Push(c context.Context, rec scraper.Metadata) {}
func (d *NoopMetadataProvider) Close()                                       {}

var (
	_ MetadataProvider = (*clickhouse.ClickhouseProvider)(nil)
	_ MetadataProvider = (*NoopMetadataProvider)(nil)
)

func InitMetadataProvider(
	ctx context.Context,
	cfg *config.MetadataConfig,
) (MetadataProvider, error) {
	switch cfg.Output {
	case config.MetadataOutputClickhouse:
		return clickhouse.NewProvider(ctx, cfg)
	case config.MetadataOutputNoop:
		return &NoopMetadataProvider{}, nil
	default:
		return nil, errors.New("unknown provider")
	}
}

type MetadataInterceptor struct {
	provider MetadataProvider
}

func NewMetadataInterceptor(provider MetadataProvider) *MetadataInterceptor {
	return &MetadataInterceptor{
		provider: provider,
	}
}

func (m *MetadataInterceptor) WrapUnary(
	next connect.UnaryFunc,
) connect.UnaryFunc {
	return connect.UnaryFunc(func(
		ctx context.Context,
		req connect.AnyRequest,
	) (connect.AnyResponse, error) {
		// Вызываем оригинальный handler
		resp, err := next(ctx, req)

		// Проверяем тип ответа и обрабатываем метаданные
		if err == nil && resp != nil {
			if scrapeResp, ok := resp.Any().(*scraper.ScrapeResponse); ok {
				if !scrapeResp.Cache.IsFromCache {
					// Извлекаем контекст для получения дополнительных данных
					// Поскольку у нас нет gin.Context, нужно передавать данные через context.Context
					m.saveURLMetadata(ctx, scrapeResp, m.provider)

					if _, err := urlparse.Parse(scrapeResp.OriginalURL); err == nil {
						m.saveDomainMetadata(ctx, scrapeResp, m.provider)
					}
				}
			}
		}

		return resp, err
	})
}

func (m *MetadataInterceptor) WrapStreamingClient(
	next connect.StreamingClientFunc,
) connect.StreamingClientFunc {
	return connect.StreamingClientFunc(func(
		ctx context.Context,
		spec connect.Spec,
	) connect.StreamingClientConn {
		return next(ctx, spec)
	})
}

func (m *MetadataInterceptor) WrapStreamingHandler(
	next connect.StreamingHandlerFunc,
) connect.StreamingHandlerFunc {
	return connect.StreamingHandlerFunc(func(
		ctx context.Context,
		conn connect.StreamingHandlerConn,
	) error {
		return next(ctx, conn)
	})
}

func (m *MetadataInterceptor) saveURLMetadata(
	c context.Context,
	resp *scraper.ScrapeResponse,
	provider MetadataProvider,
) {
	tracer := otel.Tracer("middleware")
	_, span := tracer.Start(c, "saveURLMetadata")
	defer span.End()

	provider.Push(c, resp.ToURLMetadata())
}

func (m *MetadataInterceptor) saveDomainMetadata(
	c context.Context,
	resp *scraper.ScrapeResponse,
	provider MetadataProvider,
) {
	tracer := otel.Tracer("middleware")
	_, span := tracer.Start(c, "saveDomainMetadata")
	defer span.End()

	provider.Push(c, resp.ToDomainMetadata())
}
