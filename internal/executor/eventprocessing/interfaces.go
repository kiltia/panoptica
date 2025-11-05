// Package eventprocessing contains functionality related to event processing.
package eventprocessing

import (
	"context"
	"encoding/json"
	"sync"

	"crawler/internal/executor/messaging"
	"crawler/internal/executor/taskexecutor"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"

	"github.com/google/uuid"
)

type StorageProvider interface {
	// This function saves state of Scraper response. It's used later
	// when ScraperResponseEvent is processing.
	SaveResponse(
		ctx context.Context,
		requestID uuid.UUID,
		response []byte,
	) error
	GetResponse(
		ctx context.Context,
		requestID uuid.UUID,
	) ([]byte, error)

	Close(ctx context.Context) error
}

type LockBackend interface {
	// This function tries to acquire lock domain with given request_id.
	TryLockDomain(
		ctx context.Context,
		domain string,
		requestID uuid.UUID,
	) (bool, error)
	// This function immediately releases lock domain with given request_id.
	ReleaseLock(
		ctx context.Context,
		domain string,
		requestID uuid.UUID,
	) error
}

type RequestTracker interface {
	// AddActiveRequest adds a request to the active requests list.
	AddActiveRequest(
		ctx context.Context,
		url string,
	) error
	// DeleteActiveRequest removes a request from the active requests list.
	DeleteActiveRequest(
		ctx context.Context,
		url string,
	) error
}

type RequestStateProvider interface {
	// Currently we assume that lock and tracker functionality is managed
	// by the same provider, but it can be separated in the future.
	LockBackend
	RequestTracker
	taskexecutor.HeartbeatBackend

	GetNextRequest(
		ctx context.Context,
		domain string,
	) (uuid.UUID, error)
	// This function saves data for a new crawling request.
	SaveRequestBody(
		ctx context.Context,
		requestID uuid.UUID,
		body []byte,
		domain string,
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
		requestID uuid.UUID,
	) error
	// This function returns request body for given request_id.
	GetRequestBody(
		ctx context.Context,
		requestID uuid.UUID,
	) ([]byte, error)
}

type PubSubProvider interface {
	Subscribe(
		ctx context.Context,
		channel string,
		handler func(message []byte),
	) error
	Notify(
		ctx context.Context,
		channel string,
		status string,
	) error

	// NOTE(nrydanov): Should always be called somewhere.
	Close() error

	// NOTE(nrydanov): Should be called once to init inner state and start
	// listening to all channels which we will be subscribed to.
	Listen() error
}

type EventProvider interface {
	Fire(
		ctx context.Context,
		event messaging.Event,
	) error
	// StartMessageRelay starts provider-specific workers that relay messages to Go channels
	StartMessageRelay(
		ctx context.Context,
		channels *messaging.ChannelState,
		wg *sync.WaitGroup,
	) error
}

type LLMProvider interface {
	ExtractUsefulUrls(
		ctx context.Context,
		prompt string,
		model string,
		generateConfig json.RawMessage,
		urls []urls.ScrapedURL,
	) ([]urls.ScrapedURL, string, error)
	Process(
		ctx context.Context,
		prompt string,
		model string,
		generateConfig json.RawMessage,
		content string,
	) (json.RawMessage, string, error)
}

type TaskExecutor interface {
	ExecuteRequest(
		ctx context.Context,
		addr string,
		request scraper.ScrapeRequest,
	) ([]byte, error)
	DecodeResponse(
		ctx context.Context,
		response []byte,
	) (*scraper.ScrapeResponse, error)
}
