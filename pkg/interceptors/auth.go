package interceptors

import (
	"context"
	"net/http"
	"slices"

	"crawler/pkg/errors"

	"connectrpc.com/connect"
)

const (
	APIKeyHeader = "x-api-key"
	APIKeyArg    = "api_key"
)

type AuthInterceptor struct {
	allowedKeys []string
}

func NewAuthInterceptor(allowedKeys []string) *AuthInterceptor {
	return &AuthInterceptor{
		allowedKeys: allowedKeys,
	}
}

func (m *AuthInterceptor) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return connect.UnaryFunc(func(
		ctx context.Context,
		req connect.AnyRequest,
	) (connect.AnyResponse, error) {
		key := req.Header().Get("x-api-key")
		if key == "" {
			return nil, connect.NewError(
				connect.CodePermissionDenied,
				errors.New(
					errors.ErrorTypeBadRequest,
					"No API key provided",
					errors.WithErrorCode(errors.ErrorCodeInvalidAPIKey),
				),
			)
		}

		if !slices.Contains(m.allowedKeys, key) {
			return nil, connect.NewError(
				connect.CodePermissionDenied,
				errors.New(
					errors.ErrorTypeBadRequest,
					"Invalid API key provided",
					errors.WithErrorCode(errors.ErrorCodeInvalidAPIKey),
					errors.WithDebugInfo(map[string]any{
						"input": key,
					}),
				),
			)
		}
		// Вызываем оригинальный handler
		return next(ctx, req)
	})
}

func (m *AuthInterceptor) WrapStreamingClient(
	next connect.StreamingClientFunc,
) connect.StreamingClientFunc {
	return connect.StreamingClientFunc(func(
		ctx context.Context,
		spec connect.Spec,
	) connect.StreamingClientConn {
		return next(ctx, spec)
	})
}

func (m *AuthInterceptor) WrapStreamingHandler(
	next connect.StreamingHandlerFunc,
) connect.StreamingHandlerFunc {
	return connect.StreamingHandlerFunc(func(
		ctx context.Context,
		conn connect.StreamingHandlerConn,
	) error {
		return next(ctx, conn)
	})
}

func HTTPAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queryParams := r.URL.Query()

		key, ok := queryParams[APIKeyHeader]
		delete(queryParams, APIKeyArg)

		if ok {
			if key[0] != "" {
				r.Header.Set("x-api-key", key[0])
			}
		}
		r.URL.RawQuery = queryParams.Encode()

		next.ServeHTTP(w, r)
	})
}
