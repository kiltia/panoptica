package eventprocessing

import (
	"context"
	"sync"
	"time"

	"crawler/internal/discoverer"
	"crawler/internal/executor/config"
	"crawler/internal/executor/llm"
	"crawler/internal/executor/messaging"
	"crawler/pkg/executor"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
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

type EventProcessor struct {
	state         RequestStateProvider
	pubsub        PubSubProvider
	storage       StorageProvider
	eventProvider EventProvider
	taskExecutor  TaskExecutor
	discoverer    *discoverer.Discoverer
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
	llmProcessor *llm.GeminiProcessor,
	discoverer *discoverer.Discoverer,
	config EventProcessorConfig,
) *EventProcessor {
	return &EventProcessor{
		state:         stateProvider,
		eventProvider: eventProvider,
		pubsub:        pubsubProvider,
		storage:       storageProvider,
		taskExecutor:  taskExecutor,
		llmProcessor:  llmProcessor,
		discoverer:    discoverer,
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

func (ep *EventProcessor) scraperResponseProcessor(
	ctx context.Context,
	inputCh <-chan messaging.ScraperResponseEvent,
) {
	tracer := otel.Tracer("executor.eventprocessing")

	for {
		select {
		case <-ctx.Done():
			otelzap.Ctx(ctx).Debug(
				"Scraper response processor will be closed",
			)
			return
		case ev, ok := <-inputCh:
			if !ok {
				otelzap.Ctx(ctx).Debug(
					"Scraper response channel is closed, processor is closed",
				)
				return
			}

			ctx, span := tracer.Start(
				ctx,
				"ScraperResponseProcessor.handleEvent",
				trace.WithAttributes(
					attribute.String("request_id", ev.RequestID.String()),
					attribute.String("domain", ev.Domain),
				),
			)

			otelzap.Ctx(ctx).
				Debug("Scraper response processor is ready for new event")

			err := ep.handleScraperResponse(
				ctx,
				ev,
			)
			if err != nil {
				span.RecordError(err)
				otelzap.S().Ctx(ctx).Errorw(
					"handling crawler response",
					"error", err,
				)
			}
			span.End()
		}
	}
}

func (ep *EventProcessor) scraperRequestProvessor(
	ctx context.Context,
	inputCh <-chan messaging.ScraperRequestEvent,
) {
	tracer := otel.Tracer("executor.eventprocessing")

	for {
		select {
		case <-ctx.Done():
			otelzap.Ctx(ctx).Debug("Scraper request processor will be closed")
			return
		case ev, ok := <-inputCh:
			if !ok {
				otelzap.Ctx(ctx).Debug(
					"Incoming request channel is closed, processor is closed",
				)
				return
			}

			ctx, span := tracer.Start(
				ctx,
				"ScraperRequestProcessor.handleEvent",
				trace.WithAttributes(
					attribute.String("request_id", ev.RequestID.String()),
					attribute.String("domain", ev.Domain),
				),
			)

			otelzap.Ctx(ctx).
				Debug("Scraper request processor recieved new event")

			err := ep.handleScraperRequest(
				ctx,
				ev,
			)
			if err != nil {
				span.RecordError(err)
				otelzap.S().Ctx(ctx).Errorw(
					"handling Scraper request",
					"error", err,
				)
			}
			span.End()
		}
	}
}

func (ep *EventProcessor) incomingRequestProcessor(
	ctx context.Context,
	inputCh <-chan messaging.IncomingRequestEvent,
) {
	tracer := otel.Tracer("executor.eventprocessing")

	for {
		select {
		case <-ctx.Done():
			otelzap.Ctx(ctx).Debug("Incoming request processor will be closed")
			return
		case ev, ok := <-inputCh:
			if !ok {
				return
			}
			baseRequest := ev.Request.GetBaseRequest()
			// NOTE(nrydanov): This is required as handling incoming request
			// is blocking, so we can reach the limit of processors
			// This shpuld be fixed using rate limiter + dynamic processor pool
			go func() {
				procCtx, span := tracer.Start(
					ctx,
					"IncomingRequestProcessor.handleEvent",
					trace.WithAttributes(
						attribute.String("request_id", ev.RequestID.String()),
						attribute.String("url", baseRequest.URL),
						attribute.String(
							"execution_mode",
							string(baseRequest.ExecutionMode),
						),
						attribute.String("domain", ev.Domain),
					),
				)
				defer span.End()

				procCtx, cancel := context.WithCancel(procCtx)
				defer cancel()
				var r executor.ExecutorResponse
				defer close(ev.CallbackCh)
				defer func() {
					ev.CallbackCh <- r
				}()
				handlerFunc, err := GetHandler(baseRequest.ExecutionMode)
				if err != nil {
					span.RecordError(err)
					otelzap.S().Ctx(procCtx).Fatalw(
						"getting handler",
						"error", err,
					)
					return
				}
				r = ep.handleIncomingRequest(
					procCtx,
					ev,
					handlerFunc,
				)
				if r.Error != nil {
					span.RecordError(r.Error)
				}
			}()
		}
	}
}

func (ep *EventProcessor) StartWorkers(
	ctx context.Context,
	channels ChannelState,
	wg *sync.WaitGroup,
) {
	ep.startMessageRelayWorkers(ctx, channels, wg)
	ep.startChannelWorkers(ctx, channels, wg)
}

// startMessageRelayWorkers starts message relay workers that forward messages to Go channels
func (ep *EventProcessor) startMessageRelayWorkers(
	ctx context.Context,
	channels ChannelState,
	wg *sync.WaitGroup,
) {
	if err := ep.eventProvider.StartMessageRelay(ctx, &channels, wg); err != nil {
		otelzap.S().
			Ctx(ctx).
			Errorw("starting message relay workers", "error", err)
	}
}

// startChannelWorkers starts workers for processing events from channels
func (ep *EventProcessor) startChannelWorkers(
	ctx context.Context,
	channels ChannelState,
	wg *sync.WaitGroup,
) {
	ep.startIncomingRequestWorkers(ctx, channels, wg)
	ep.startScraperRequestWorkers(ctx, channels, wg)
	ep.startScraperResponseWorkers(ctx, channels, wg)
}

// startIncomingRequestWorkers starts workers for incoming request processing
func (ep *EventProcessor) startIncomingRequestWorkers(
	ctx context.Context,
	channels ChannelState,
	wg *sync.WaitGroup,
) {
	wg.Add(ep.config.Worker.IncomingRequestWorkers)
	for range ep.config.Worker.IncomingRequestWorkers {
		go func() {
			defer func() {
				wg.Done()
				otelzap.Ctx(ctx).Debug("Incoming request worker is closed")
			}()
			ep.incomingRequestProcessor(ctx, channels.IncomingRequests)
		}()
	}
	otelzap.S().Ctx(ctx).Infow(
		"Started incoming request workers",
		"count", ep.config.Worker.IncomingRequestWorkers,
	)
}

// startScraperRequestWorkers starts workers for scraper request processing
func (ep *EventProcessor) startScraperRequestWorkers(
	ctx context.Context,
	channels ChannelState,
	wg *sync.WaitGroup,
) {
	wg.Add(ep.config.Worker.MaxParallelRequests)
	for range ep.config.Worker.MaxParallelRequests {
		go func() {
			defer func() {
				wg.Done()
				otelzap.Ctx(ctx).Debug("Scraper request worker is closed")
			}()
			ep.scraperRequestProvessor(ctx, channels.ScraperRequests)
		}()
	}
	otelzap.S().Ctx(ctx).Infow(
		"Started scraper request workers",
		"count", ep.config.Worker.MaxParallelRequests,
	)
}

// startScraperResponseWorkers starts workers for scraper response processing
func (ep *EventProcessor) startScraperResponseWorkers(
	ctx context.Context,
	channels ChannelState,
	wg *sync.WaitGroup,
) {
	wg.Add(ep.config.Worker.ScraperResponseWorkers)
	for range ep.config.Worker.ScraperResponseWorkers {
		go func() {
			defer func() {
				wg.Done()
				otelzap.Ctx(ctx).Debug("Scraper response worker is closed")
			}()
			ep.scraperResponseProcessor(ctx, channels.ScraperResponses)
		}()
	}
	otelzap.S().Ctx(ctx).Infow(
		"Started scraper response workers",
		"count", ep.config.Worker.ScraperResponseWorkers,
	)
}
