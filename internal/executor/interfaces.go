package internal

import (
	"context"

	"crawler/pkg/parse"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type RequestStateProvider interface {
	GetNextRequest(
		ctx context.Context,
		domain string,
	) (string, error)
	// This function saves data for a new crawling request.
	SaveRequestBody(
		ctx context.Context,
		requestId uuid.UUID,
		body []byte,
		domain string,
	) error
	// This functions tracks active requests per domain.
	AddActiveRequest(
		ctx context.Context,
		url string,
	) error
	// This function is used to track active requests per domain
	// It should always be called after AddActiveRequest when request
	// is finished.
	DeleteActiveRequest(
		ctx context.Context,
		url string,
	) error
	// This function is called when we can't acquire domain lock and want
	// to execute these request later.
	AddPendingRequests(
		ctx context.Context,
		uuids []uuid.UUID,
		domain string,
	) error
	// This function is used to clear request data after it is processed.
	ClearRequestData(
		ctx context.Context,
		domain string,
		requestId uuid.UUID,
	) error
	// This function tries to acquire lock domain with given request_id.
	TryLockDomain(
		ctx context.Context,
		domain string,
		requestId uuid.UUID,
	) (bool, error)
	// This function immediately releases lock domain with given request_id.
	ReleaseLock(
		ctx context.Context,
		domain string,
		requestId uuid.UUID,
	) error
	// This function is used to send periodic heartbeat to ensure that
	// task processor is still alive.
	Heartbeat(ctx context.Context, key string) error
	// This function returns request body for given request_id.
	GetRequestBody(
		ctx context.Context,
		requestId uuid.UUID,
	) ([]byte, error)
}

type PubSubProvider interface {
	Subscribe(
		logger *zap.SugaredLogger,
		ctx context.Context,
		channel string,
		handler func(message []byte),
	)
	// This function saves state of Crawler response. It's used later
	// when CrawlerResponseEvent is processing.
	SaveResponse(
		ctx context.Context,
		requestId uuid.UUID,
		response []byte,
	) error
}

type EventProvider interface {
	FireCrawlerResponse(
		logger *zap.SugaredLogger,
		e *CrawlerResponseEvent,
	) error
	FireCrawlerRequest(logger *zap.SugaredLogger, e *CrawlerRequestEvent) error
	FireIncomingRequest(
		logger *zap.SugaredLogger,
		e *IncomingRequestEvent,
	) error
}

type TaskExecutor interface {
	PerformRequest(
		state RequestStateProvider,
		ctx context.Context,
		r *CrawlerRequestEvent,
		body parse.ParseRequest,
	) (parse.CrawlerResponse, error)
}
