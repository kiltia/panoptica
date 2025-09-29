package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"

	"crawler/cmd/executor/api"
	"crawler/gen/protos/executor/v1/v1connect"
	"crawler/internal/discoverer"
	"crawler/internal/executor"
	"crawler/internal/executor/config"
	ep "crawler/internal/executor/eventprocessing"
	"crawler/internal/executor/llm"
	"crawler/internal/executor/messaging"
	"crawler/internal/executor/taskexecutor"
	ss "crawler/internal/scraper/server"
	pubconfig "crawler/pkg/config"
	"crawler/pkg/launch"
	pkglog "crawler/pkg/log"
	"crawler/pkg/openapi"
	"crawler/pkg/telemetry"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
	"connectrpc.com/vanguard"
	"github.com/rs/cors"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.akshayshah.org/connectproto"
	"go.opentelemetry.io/otel"
	"go.uber.org/zap"
	"google.golang.org/protobuf/encoding/protojson"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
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

	launch.Launch(func(ctx context.Context, wg *sync.WaitGroup) {
		otelShutdown, err := telemetry.InitOTel(ctx, &sharedCfg.OTel)
		tracer := otel.Tracer("executor.launch")
		ctx, span := tracer.Start(ctx, "Launch")
		defer span.End()

		if err != nil {
			otelzap.S().
				Ctx(ctx).
				Fatalw("initializing OpenTelemetry", zap.Error(err))
		}

		wg.Go(func() {
			<-ctx.Done()
			if err := otelShutdown(context.Background()); err != nil {
				otelzap.S().
					Ctx(ctx).
					Errorw("OpenTelemetry cleanup failed", zap.Error(err))
			}
		})

		clients := executor.NewClientContainer(&cfg)

		wg.Go(func() {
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
			channels := ep.ChannelState{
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
				initEventProvider(ctx, &cfg, channels),
				initPubSubProvider(ctx, &cfg, clients),
				storageProvider,
				taskexecutor.NewRPCExecutor(&cfg.Executor),
				llmProcessor,
				discoverer,
				ep.CreateEventProcessorConfig(&cfg.Executor, cfg.Runtime),
			)
			otelzap.L().Ctx(ctx).Info("Starting event processor workers")
			eventProcessor.StartWorkers(ctx, channels, wg)

			wg.Go(func() {
				<-ctx.Done()
				if err := pubsubProvider.Close(); err != nil {
					otelzap.S().
						Ctx(ctx).
						Errorw("closing pubsub provider", zap.Error(err))
				}
			})
			server := api.NewExecutorServer(&channels)

			opt := connectproto.WithJSON(
				protojson.MarshalOptions{
					EmitDefaultValues: true,
					EmitUnpopulated:   true,
				},
				protojson.UnmarshalOptions{},
			)

			interceptor, err := validate.NewInterceptor()
			if err != nil {
				otelzap.S().
					Ctx(ctx).
					Fatalw("initializing interceptor", zap.Error(err))
			}
			path, handler := v1connect.NewExecutorServiceHandler(
				server,
				connect.WithInterceptors(interceptor),
				opt,
			)
			services := []*vanguard.Service{
				vanguard.NewService(path, handler),
			}
			transcoder, err := vanguard.NewTranscoder(services)
			if err != nil {
				otelzap.S().Ctx(ctx).Fatalw("starting vanguard", zap.Error(err))
			}
			mux := http.NewServeMux()
			mux.Handle("/", transcoder)
			mux.HandleFunc(
				"/v1/openapi.yaml",
				func(w http.ResponseWriter, r *http.Request) {
					http.ServeFile(
						w,
						r,
						"gen/protos/executor/v1/executor.openapi.yaml",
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
				"/v1/docs",
				openapi.ScalarHandler("/v1/openapi.yaml"),
			)

			cors := cors.New(cors.Options{
				AllowedOrigins: []string{"*"},
				AllowedMethods: []string{"GET", "POST"},
				AllowedHeaders: []string{"*"},
			})
			httpHandler := cors.Handler(h2c.NewHandler(mux, &http2.Server{}))

			if err := http.ListenAndServe(fmt.Sprintf("%s:%d", sharedCfg.Server.Host, sharedCfg.Server.Port), httpHandler); err != nil {
				if errors.Is(err, http.ErrServerClosed) {
					otelzap.S().Ctx(ctx).Infow("Server is closed")
					ss.OnShutdown()
				} else {
					otelzap.S().Ctx(ctx).Fatalw("starting up server", zap.Error(err))
				}
			}
		})
		otelzap.S().Ctx(ctx).
			Infof("Server is running on %s:%d", sharedCfg.Server.Host, sharedCfg.Server.Port)
	})
}
