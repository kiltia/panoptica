// Package launch contains common server launch logic.
package launch

import (
	"context"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"crawler/pkg/config"
	"crawler/pkg/telemetry"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.uber.org/zap"
)

func Launch(
	sharedCfg *config.Config,
	f func(context.Context, *sync.WaitGroup),
) {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()
	defer func() {
		// make sure all pending messages are flushed before exiting
		_ = zap.S().Sync()
	}()

	wg := sync.WaitGroup{}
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

	go f(ctx, &wg)

	<-ctx.Done() // wait for the termination signal
	zap.S().Info(
		"Shutting down gracefully, Ctrl+C to force.",
	)

	done := make(
		chan bool,
	)

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer shutdownCancel()

	forceCtx, forceCancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer forceCancel()

	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		zap.S().Info(
			"All work is done, shutting down",
		)
	case <-forceCtx.Done():
		zap.S().Info(
			"Server is shutdown forcefully",
		)
	case <-shutdownCtx.Done():
		zap.S().Info(
			"Shutdown timeout exceeded, forceful shutdown",
		)
	}
}
