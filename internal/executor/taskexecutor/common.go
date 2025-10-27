package taskexecutor

import (
	"context"
	"fmt"
	"time"

	s "crawler/internal/executor/state"

	"go.uber.org/zap"
)

type HeartbeatBackend interface {
	// This function is used to send periodic heartbeat to ensure that
	// task executor is still alive.
	Heartbeat(ctx context.Context, key string) error
}

func StartHeartbeat(
	requestCtx context.Context,
	interval time.Duration,
	backend HeartbeatBackend,
	domain string,
) {
	for {
		select {
		case <-requestCtx.Done():
			return
		case <-time.After(interval):
			key := fmt.Sprintf(
				"%s:%s:%s",
				s.CrawlingPrefix,
				domain,
				s.RedisInProgressPostfix,
			)
			err := backend.Heartbeat(requestCtx, key)
			if err != nil {
				zap.S().Error("sending heartbeat", "error", err)
			}
		}
	}
}
