package execution

import (
	"context"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"crawler/pkg/log"
)

func Launch(f func(context.Context, *sync.WaitGroup)) {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()
	defer func() {
		// make sure all pending messages are flushed before exiting
		_ = log.S.Sync()
	}()

	wg := sync.WaitGroup{}

	go f(ctx, &wg)

	<-ctx.Done() // wait for the termination signal
	log.S.Info(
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
