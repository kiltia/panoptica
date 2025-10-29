package eventprocessing

import (
	"context"
	"time"

	"crawler/internal/discoverer"
	"crawler/internal/executor/config"
	"crawler/internal/executor/llm"
	"crawler/internal/executor/messaging"

	"golang.org/x/sync/semaphore"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// ConcurrencyConfig contains configuration for EventProcessor workers
type ConcurrencyConfig struct {
	IncomingRequestLimit int
	ScraperRequestLimit  int
	ScraperResponseLimit int
	LLMTaskParallelism   int
	LLMTaskLimit         int
	EventProvider        config.EventProviderType
}

// TaskExecutorConfig contains configuration needed for task execution
type TaskExecutorConfig struct {
	SimpleAddress   string
	HeadlessAddress string
	SimpleTimeout   time.Duration
	HeadlessTimeout time.Duration
	UrlsHardLimit   int
}

// EventProcessorConfig combines all configuration needed by EventProcessor
type EventProcessorConfig struct {
	Concurrency  ConcurrencyConfig
	TaskExecutor TaskExecutorConfig
}

type EventProcessor struct {
	Channels *ChannelState

	state         RequestStateProvider
	pubsub        PubSubProvider
	storage       StorageProvider
	eventProvider EventProvider
	taskExecutor  TaskExecutor
	discoverer    *discoverer.Discoverer
	llmProcessor  *llm.GeminiProcessor
	config        EventProcessorConfig

	scraperRequestSema  *semaphore.Weighted
	scraperResponseSema *semaphore.Weighted
}

func NewEventProcessor(
	stateProvider RequestStateProvider,
	eventProvider EventProvider,
	pubsubProvider PubSubProvider,
	storageProvider StorageProvider,
	taskExecutor TaskExecutor,
	llmProcessor *llm.GeminiProcessor,
	discoverer *discoverer.Discoverer,
	channels *ChannelState,
	config EventProcessorConfig,
) *EventProcessor {
	return &EventProcessor{
		Channels:      channels,
		state:         stateProvider,
		eventProvider: eventProvider,
		pubsub:        pubsubProvider,
		storage:       storageProvider,
		taskExecutor:  taskExecutor,
		llmProcessor:  llmProcessor,
		discoverer:    discoverer,
		config:        config,
		scraperRequestSema: semaphore.NewWeighted(
			int64(config.Concurrency.ScraperRequestLimit),
		),
		scraperResponseSema: semaphore.NewWeighted(
			int64(config.Concurrency.ScraperResponseLimit),
		),
	}
}

// CreateEventProcessorConfig creates EventProcessorConfig from full config
func CreateEventProcessorConfig(
	execCfg *config.ExecutorConfig,
	runtimeCfg config.RuntimeConfig,
) EventProcessorConfig {
	return EventProcessorConfig{
		Concurrency: ConcurrencyConfig{
			IncomingRequestLimit: runtimeCfg.IncomingRequestLimit,
			ScraperRequestLimit:  runtimeCfg.ScraperRequestLimit,
			ScraperResponseLimit: runtimeCfg.ScraperResponseLimit,
			LLMTaskParallelism:   runtimeCfg.TaskParallelism,
			EventProvider:        runtimeCfg.EventProvider,
		},
		TaskExecutor: TaskExecutorConfig{
			SimpleAddress:   execCfg.GetSimpleAddress(),
			HeadlessAddress: execCfg.GetHeadlessAddress(),
			SimpleTimeout:   execCfg.SimpleTimeout,
			HeadlessTimeout: execCfg.HeadlessTimeout,
			UrlsHardLimit:   execCfg.UrlsHardLimit,
		},
	}
}

func (ep *EventProcessor) Listen(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			select {
			case ev, ok := <-ep.Channels.ScraperRequests:
				otelzap.Ctx(ctx).Debug("Handling ScraperRequestEvent")
				if !ok {
					otelzap.Ctx(ctx).Debug(
						"Scraper request channel is closed, processor is closed",
					)
					return
				}
				handlerCtx, cancel := context.WithCancel(ev.Context)
				context.AfterFunc(ctx, cancel)
				go processEvent(handlerCtx, &ev, ep.handleScraperRequest)
			case ev, ok := <-ep.Channels.ScraperResponses:
				otelzap.Ctx(ctx).Debug("Handling ScraperResponseEvent")
				if !ok {
					otelzap.Ctx(ctx).Debug(
						"Scraper response channel is closed, processor is closed",
					)
					return
				}
				handlerCtx, cancel := context.WithCancel(ev.Context)
				context.AfterFunc(handlerCtx, cancel)
				go processEvent(ctx, &ev, ep.handleScraperResponse)
			case ev, ok := <-ep.Channels.IncomingRequests:
				otelzap.Ctx(ctx).Debug("Handling IncomingRequestEvent")
				if !ok {
					otelzap.Ctx(ctx).Debug(
						"Incoming request channel is closed, processor is closed",
					)
					return
				}
				handlerCtx, cancel := context.WithCancel(ev.Context)
				context.AfterFunc(ctx, cancel)
				go processEvent(handlerCtx, &ev, ep.handleIncomingRequest)
			}

		}
	}
}

func processEvent[T messaging.Event](
	ctx context.Context,
	ev T,
	handler func(context.Context, T) error,
) {
	base := ev.GetBase()
	tracer := otel.Tracer("executor.eventprocessing")
	ctx, span := tracer.Start(
		ctx,
		"ScraperRequestProcessor.handleEvent",
		trace.WithAttributes(
			attribute.String("request_id", base.RequestID.String()),
			attribute.String("domain", base.Domain),
		),
	)
	defer span.End()

	err := handler(ctx, ev)
	if err != nil {
		span.RecordError(err)
		otelzap.S().Ctx(ctx).Errorw(
			"handling event",
			"error", err,
		)
	}
}
