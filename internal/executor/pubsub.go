package internal

import (
	"context"
	"fmt"

	"crawler/internal/executor/state"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type RedisPubSub struct {
	Client *redis.Client
}

// This function requires creating special context with cancel.
// You should always close context after required actions are made.
func (r RedisPubSub) Subscribe(
	logger *zap.SugaredLogger,
	ctx context.Context,
	channel string,
	handler func(message []byte),
) {
	pubsub := r.Client.Subscribe(
		ctx,
		channel,
	)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				message, err := pubsub.ReceiveMessage(ctx)
				if err != nil {
					logger.Debug(
						"Got error while recieving redis event",
					)
				}
				handler([]byte(message.Payload))
			}
		}
	}()
}

func (r RedisPubSub) SaveResponse(
	ctx context.Context,
	requestId uuid.UUID,
	response []byte,
) error {
	key := fmt.Sprintf(
		"%s:%s:%s",
		state.RedisPrefix,
		requestId,
		state.RedisResponsePostfix,
	)
	return r.Client.Publish(ctx, key, response).Err()
}
