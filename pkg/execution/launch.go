package execution

import (
	"context"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"crawler/pkg/log"

	"go.uber.org/zap"
)

func Launch(f func(context.Context, *sync.WaitGroup)) {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()

	logger, err := zap.NewDevelopment()
	log.S = logger.Sugar()
	defer func() {
		_ = log.S.Sync()
	}()
	if err != nil {
		logger.Fatal("Failed to initialize logger")
	}

	wg := sync.WaitGroup{}

	go f(ctx, &wg)

	<-ctx.Done() // wait for the termination signal
	logger.Info(
		"Shutting down gracefully, Ctrl+C to force.",
	)

	done := make(
		chan bool,
	)

	shutdownCtx, _ := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	shutdownCtx, shutdownCancel := context.WithTimeout(
		shutdownCtx,
		time.Duration(10)*time.Second,
	)
	defer shutdownCancel()

	go func() {
		wg.Wait()
		done <- true
	}()

	select {
	case <-done:
		log.S.Info(
			"All work is done, shutting down",
		)
	case <-shutdownCtx.Done():
		if shutdownCtx.Err() != context.DeadlineExceeded {
			log.S.Info(
				"Server is shutdown forcefully",
			)
		} else {
			log.S.Info(
				"Shutdown timeout exceeded, forceful shutdown",
			)
		}
	}
}
