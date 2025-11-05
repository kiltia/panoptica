package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"sync"

	apiconnect "crawler/gen/protos/executor/executorconnect"
	"crawler/internal/discoverer"
	"crawler/internal/executor"
	"crawler/internal/executor/config"
	ep "crawler/internal/executor/eventprocessing"
	"crawler/internal/executor/llm"
	"crawler/internal/executor/messaging"
	"crawler/internal/executor/taskexecutor"
	pubconfig "crawler/pkg/config"
	"crawler/pkg/interceptors"
	"crawler/pkg/launch"
	pkglog "crawler/pkg/log"
	"crawler/pkg/openapi"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
	"connectrpc.com/vanguard"
	"github.com/rs/cors"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.akshayshah.org/connectproto"
	"go.uber.org/zap"
	"google.golang.org/protobuf/encoding/protojson"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

func initEventProcessor(
	ctx context.Context,
	cfg config.Config,
	wg *sync.WaitGroup,
) *ep.EventProcessor {
	channels := messaging.ChannelState{
		IncomingRequests: make(
			chan messaging.IncomingRequestEvent,
		),
		ScraperRequests: make(
			chan messaging.ScraperRequestEvent,
		),
		ScraperResponses: make(
			chan messaging.ScraperResponseEvent,
		),
	}

	clients := executor.NewClientContainer(&cfg)
	otelzap.L().Ctx(ctx).Debug("Initializing discoverer")
	discoverer, err := discoverer.NewFromFile(
		cfg.Discoverer.PathFeatureExtractorPath,
		cfg.Discoverer.TextFeatureExtractorPath,
		cfg.Discoverer.LogisticRegressionPath,
		cfg.Discoverer.LogregThreshold,
		cfg.Discoverer.UsefulLinkThreshold,
	)
	if err != nil {
		otelzap.S().Ctx(ctx).Fatalw(
			"initializing discoverer",
			zap.Error(err),
		)
	} else {
		otelzap.L().Ctx(ctx).Info("Discoverer initialized")
	}

	storageProvider := initStorageProvider(ctx, &cfg, clients)
	// NOTE(nrydanov): Currently the only one implementation
	pubsubProvider := initPubSubProvider(ctx, &cfg, clients)
	// NOTE(nrydanov): Underlying goroutine will automatically close on
	// pubsubProvider.Close() call.
	if err := pubsubProvider.Listen(); err != nil {
		otelzap.S().
			Ctx(ctx).
			Fatalw("listening to pubsub", zap.Error(err))
	}
	// Clean up pubsub when context is cancelled
	llmProcessor := llm.NewGeminiProcessor(
		clients.GetGemini(),
		cfg.Gemini.Timeout,
	)
	eventProcessor := ep.NewEventProcessor(
		initStateProvider(ctx, &cfg, clients),
		initEventProvider(ctx, &cfg, &channels),
		initPubSubProvider(ctx, &cfg, clients),
		storageProvider,
		taskexecutor.NewRPCExecutor(&cfg.Executor),
		llmProcessor,
		discoverer,
		&channels,
		ep.CreateEventProcessorConfig(&cfg.Executor, cfg.Runtime),
	)

	otelzap.L().Ctx(ctx).Info("Starting event processor workers")
	go eventProcessor.Listen(ctx)

	wg.Go(func() {
		<-ctx.Done()
		if err := pubsubProvider.Close(); err != nil {
			otelzap.S().
				Ctx(ctx).
				Errorw("closing pubsub provider", zap.Error(err))
		}
	})

	return eventProcessor
}

const (
	MaxReadSize = 1024 * 1024 * 500
	MaxSendSize = 1024 * 1024 * 500
)

func main() {
	var sharedCfg pubconfig.Config
	var cfg config.Config
	if err := pubconfig.Load(&sharedCfg); err != nil {
		log.Fatalf("loading shared config: %v", err)
	}
	if err := pubconfig.Load(&cfg); err != nil {
		log.Fatalf("loading service config: %v", err)
	}

	pkglog.Init(&sharedCfg.Log)

	launch.Launch(&sharedCfg, func(ctx context.Context, wg *sync.WaitGroup) {
		path, handler := apiconnect.NewExecutorServiceHandler(
			NewGrpcService(
				executor.NewExecutorService(initEventProcessor(ctx, cfg, wg)),
			),
			connect.WithReadMaxBytes(MaxReadSize),
			connect.WithSendMaxBytes(MaxSendSize),
			connect.WithInterceptors(validate.NewInterceptor()),
			connectproto.WithJSON(
				protojson.MarshalOptions{
					EmitDefaultValues: true,
					EmitUnpopulated:   true,
				},
				protojson.UnmarshalOptions{},
			),
		)
		services := []*vanguard.Service{
			vanguard.NewService(path, handler),
		}
		transcoder, err := vanguard.NewTranscoder(services)
		if err != nil {
			otelzap.S().Ctx(ctx).Fatalw("starting vanguard", zap.Error(err))
		}
		mux := http.NewServeMux()

		mux.Handle(
			"/",
			interceptors.HTTPAuthMiddleware(
				interceptors.ResponseMiddleware(transcoder),
			),
		)
		mux.HandleFunc(
			"/openapi.yaml",
			func(w http.ResponseWriter, r *http.Request) {
				http.ServeFile(
					w,
					r,
					"gen/protos/executor/executor.openapi.yaml",
				)
			},
		)
		mux.Handle(
			"/static/",
			http.StripPrefix(
				"/static/",
				http.FileServer(http.Dir("static")),
			),
		)
		mux.HandleFunc(
			"/docs",
			openapi.ScalarHandler("/openapi.yaml"),
		)
		mux.HandleFunc(
			"/ping",
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			},
		)
		// As there's no others handlers on DefaultServeMux except pprof,
		// we can use it to serve pprof handlers.
		mux.HandleFunc(
			"/debug/pprof/", http.DefaultServeMux.ServeHTTP,
		)

		cors := cors.New(cors.Options{
			AllowedOrigins: []string{"*"},
			AllowedMethods: []string{"GET", "POST"},
			AllowedHeaders: []string{"*"},
		})
		httpHandler := cors.Handler(h2c.NewHandler(mux, &http2.Server{}))

		wg.Go(func() {
			if err := http.ListenAndServe(fmt.Sprintf("%s:%d", sharedCfg.Server.Host, sharedCfg.Server.Port), httpHandler); err != nil {
				if errors.Is(err, http.ErrServerClosed) {
					otelzap.S().Ctx(ctx).Infow("Server is closed")
				} else {
					otelzap.S().Ctx(ctx).Fatalw("starting up server", zap.Error(err))
				}
			}
		})
		otelzap.S().Ctx(ctx).
			Infof("Server is running on %s:%d", sharedCfg.Server.Host, sharedCfg.Server.Port)
	})
}
