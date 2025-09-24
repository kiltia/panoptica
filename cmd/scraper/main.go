package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"

	"crawler/cmd/scraper/handlers"
	"crawler/gen/protos/scraper/v1/v1connect"
	"crawler/internal/scraper/config"
	ss "crawler/internal/scraper/server"
	pubconfig "crawler/pkg/config"
	"crawler/pkg/launch"
	pkglog "crawler/pkg/log"
	"crawler/pkg/telemetry"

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

var docsTemplate = `
<!doctype html>
<html>
  <head>
    <title>Scalar API Reference</title>
    <meta charset="utf-8" />
    <meta
      name="viewport"
      content="width=device-width, initial-scale=1" />
  </head>

  <body>
    <div id="app"></div>

    <!-- Load the Script -->
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>

    <!-- Initialize the Scalar API Reference -->
    <script>
      Scalar.createApiReference('#app', {
        // The URL of the OpenAPI/Swagger document
        url: '/%s/openapi.yaml',
        // Avoid CORS issues
        proxyUrl: 'https://proxy.scalar.com',
      })
    </script>
  </body>
</html>
	`

func docHandler(version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		html := fmt.Sprintf(docsTemplate, version)
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(html))
	}
}

func main() {
	var sharedCfg pubconfig.Config
	var cfg config.Config
	if err := pubconfig.Load(&sharedCfg); err != nil {
		log.Fatalf("loading shared config: %v", err)
	}
	if err := pubconfig.Load(&cfg); err != nil {
		log.Fatalf("loading service config: %v", err)
	}
	interceptor, err := validate.NewInterceptor()
	if err != nil {
		log.Fatalf("initializing interceptor: %v", err)
	}

	pkglog.Init(&sharedCfg.Log)

	cors := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
	})

	launch.Launch(func(ctx context.Context, wg *sync.WaitGroup) {
		otelShutdown, err := telemetry.InitOTel(ctx, &sharedCfg.OTel)
		if err != nil {
			zap.S().Fatalw("initializing OpenTelemetry", zap.Error(err))
		}

		wg.Go(func() {
			<-ctx.Done()
			if err := otelShutdown(context.Background()); err != nil {
				zap.S().Errorw("OpenTelemetry clenup failed", zap.Error(err))
			}
		})

		wg.Go(func() {
			if err := ss.OnStartup(ctx, &cfg); err != nil {
				zap.S().Fatalw("startup application", "error", err)
			}
			mux := http.NewServeMux()
			serv := &handlers.ScraperServer{}

			opt := connectproto.WithJSON(
				protojson.MarshalOptions{EmitDefaultValues: true},
				protojson.UnmarshalOptions{},
			)

			path, handler := v1connect.NewScraperServiceHandler(
				serv,
				connect.WithInterceptors(interceptor),
				opt,
			)
			services := []*vanguard.Service{
				vanguard.NewService(path, handler),
			}
			transcoder, err := vanguard.NewTranscoder(services)
			if err != nil {
				zap.S().Fatalw("starting vanguard", "error", err)
			}
			mux.Handle("/", transcoder)
			mux.HandleFunc(
				"/v1/openapi.yaml",
				func(w http.ResponseWriter, r *http.Request) {
					http.ServeFile(
						w,
						r,
						"gen/protos/scraper/v1/scrape.openapi.yaml",
					)
				},
			)

			mux.HandleFunc("/v1/docs", docHandler("v1"))

			httpHandler := cors.Handler(h2c.NewHandler(mux, &http2.Server{}))

			if err := http.ListenAndServe(fmt.Sprintf("%s:%d", sharedCfg.Server.Host, sharedCfg.Server.Port), httpHandler); err != nil {
				if errors.Is(err, http.ErrServerClosed) {
					zap.S().Infow("Server is closed", "error", err)
					ss.OnShutdown()
				} else {
					zap.S().Fatalw("startup application", "error", err)
				}
			}
		})
		zap.S().
			Infof("Server is running on %s:%d", sharedCfg.Server.Host, sharedCfg.Server.Port)
	})
}
