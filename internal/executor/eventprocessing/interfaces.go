// Package eventprocessing contains functionality related to event processing.
package eventprocessing

import (
	"context"
	"sync"
	"time"

	"crawler/internal/executor/config"
	"crawler/internal/executor/llm"
	"crawler/internal/executor/messaging"
	"crawler/internal/executor/taskexecutor"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"

	"github.com/google/uuid"
	"resty.dev/v3"
)

// WorkerConfig contains configuration for EventProcessor workers
type WorkerConfig struct {
	IncomingRequestWorkers int
	MaxParallelRequests    int
	ScraperResponseWorkers int
	TaskParallelism        int
	EventProvider          config.EventProviderType
}

// TaskExecutorConfig contains configuration needed for task execution
type TaskExecutorConfig struct {
	SimpleAddress   string
	HeadlessAddress string
	RequestTimeout  time.Duration
	UrlsHardLimit   int
}

// EventProcessorConfig combines all configuration needed by EventProcessor
type EventProcessorConfig struct {
	Worker       WorkerConfig
	TaskExecutor TaskExecutorConfig
}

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

type HeartbeatBackend interface {
	Heartbeat(
		ctx context.Context,
		key string,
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
	HeartbeatBackend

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
		channels *ChannelState,
		wg *sync.WaitGroup,
	) error
}

type LLMProvider interface {
	ExtractUsefulUrls(
		ctx context.Context,
		prompt string,
		urls []urls.ScrapedURL,
	) ([]string, error)
	ProcessPage(
		ctx context.Context,
		prompt string,
		content string,
	) (string, error)
	ProcessResponse(
		ctx context.Context,
		prompt string,
		content string,
	) (string, error)
}

type TaskExecutor interface {
	PerformRequest(
		state RequestStateProvider,
		ctx context.Context,
		r messaging.ScraperRequestEvent,
		body scraper.ScrapeRequest,
	) ([]byte, error)
}

type EventProcessor struct {
	state         RequestStateProvider
	pubsub        PubSubProvider
	storage       StorageProvider
	eventProvider EventProvider
	taskExecutor  TaskExecutor
	httpClient    *resty.Client
	llmProcessor  *llm.GeminiProcessor
	config        EventProcessorConfig
}

func NewEventProcessor(
	stateProvider RequestStateProvider,
	eventProvider EventProvider,
	pubsubProvider PubSubProvider,
	storageProvider StorageProvider,
	taskExecutor TaskExecutor,
	httpClient *resty.Client,
	llmProcessor *llm.GeminiProcessor,
	config EventProcessorConfig,
) *EventProcessor {
	return &EventProcessor{
		state:         stateProvider,
		eventProvider: eventProvider,
		pubsub:        pubsubProvider,
		storage:       storageProvider,
		taskExecutor:  taskExecutor,
		httpClient:    httpClient,
		llmProcessor:  llmProcessor,
		config:        config,
	}
}

// CreateEventProcessorConfig creates EventProcessorConfig from full config
func CreateEventProcessorConfig(
	execCfg *config.ExecutorConfig,
	runtimeCfg config.RuntimeConfig,
) EventProcessorConfig {
	return EventProcessorConfig{
		Worker: WorkerConfig{
			IncomingRequestWorkers: runtimeCfg.IncomingRequestWorkers,
			MaxParallelRequests:    runtimeCfg.MaxParallelRequests,
			ScraperResponseWorkers: runtimeCfg.ScraperResponseWorkers,
			TaskParallelism:        runtimeCfg.TaskParallelism,
			EventProvider:          runtimeCfg.EventProvider,
		},
		TaskExecutor: TaskExecutorConfig{
			SimpleAddress:   execCfg.GetSimpleAddress(),
			HeadlessAddress: execCfg.GetHeadlessAddress(),
			RequestTimeout:  execCfg.RequestTimeout,
			UrlsHardLimit:   execCfg.UrlsHardLimit,
		},
	}
}
