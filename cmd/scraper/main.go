package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"sync"

	apiconnect "crawler/gen/protos/scraper/scraperconnect"
	"crawler/internal/scraper"
	"crawler/internal/scraper/config"
	pubconfig "crawler/pkg/config"
	"crawler/pkg/interceptors"
	"crawler/pkg/launch"
	pkglog "crawler/pkg/log"
	"crawler/pkg/openapi"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
	"connectrpc.com/vanguard"
	"github.com/rs/cors"
	"go.akshayshah.org/connectproto"
	"google.golang.org/protobuf/encoding/protojson"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"go.uber.org/zap"
)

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

	cors := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
	})

	launch.Launch(&sharedCfg, func(ctx context.Context, wg *sync.WaitGroup) {
		mux := http.NewServeMux()
		provider, err := interceptors.InitMetadataProvider(ctx, &cfg.Metadata)
		if err != nil {
			zap.S().Fatalw("initializing metadata provider", "error", err)
		}

		svc, err := scraper.NewScraperService(ctx, &cfg)
		if err != nil {
			zap.S().Fatalw("initializing scraper service", "error", err)
		}
		mws := []connect.Interceptor{
			validate.NewInterceptor(),
			interceptors.NewMetadataInterceptor(provider),
		}
		if sharedCfg.Server.EnableAuth {
			mws = append(
				mws,
				interceptors.NewAuthInterceptor(cfg.AllowedAPIKeys),
			)
		}
		path, handler := apiconnect.NewScraperServiceHandler(
			&GrpcService{ScraperService: svc},
			connect.WithReadMaxBytes(MaxReadSize),
			connect.WithSendMaxBytes(MaxSendSize),

			connect.WithInterceptors(
				mws...,
			),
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
			zap.S().Fatalw("starting vanguard", "error", err)
		}
		mux.HandleFunc(
			"/openapi.yaml",
			func(w http.ResponseWriter, r *http.Request) {
				http.ServeFile(
					w,
					r,
					"gen/protos/scraper/scrape.openapi.yaml",
				)
			},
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

		mux.Handle(
			"/",
			interceptors.HTTPAuthMiddleware(
				interceptors.ResponseMiddleware(transcoder),
			),
		)
		// As there's no others handlers on DefaultServeMux except pprof,
		// we can use it to serve pprof handlers.
		mux.HandleFunc(
			"/debug/pprof/", http.DefaultServeMux.ServeHTTP,
		)
		httpHandler := cors.Handler(h2c.NewHandler(mux, &http2.Server{}))
		wg.Go(func() {
			if err := http.ListenAndServe(fmt.Sprintf("%s:%d", sharedCfg.Server.Host, sharedCfg.Server.Port), httpHandler); err != nil {
				if errors.Is(err, http.ErrServerClosed) {
					zap.S().Infow("Server is closed")
				} else {
					zap.S().Fatalw("startup application", "error", err)
				}
			}
		})
		zap.S().
			Infof("Server is running on %s:%d", sharedCfg.Server.Host, sharedCfg.Server.Port)
	})
}
