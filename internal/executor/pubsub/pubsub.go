package pubsub

import (
	"context"
	"fmt"

	"crawler/internal/executor/state"
	"crawler/pkg/log"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type RedisPubSub struct {
	client  *redis.Client
	pubsub  *redis.PubSub
	mapping map[string]chan *redis.Message
}

func NewRedisPubSub(ctx context.Context, client *redis.Client) *RedisPubSub {
	return &RedisPubSub{
		client:  client,
		pubsub:  client.Subscribe(ctx),
		mapping: make(map[string]chan *redis.Message),
	}
}

func (r *RedisPubSub) Close() error {
	return r.pubsub.Close()
}

func (r *RedisPubSub) startListening(
	ctx context.Context,
	channel string,
) (chan *redis.Message, error) {
	goCh := make(chan *redis.Message)
	err := r.pubsub.Subscribe(ctx, channel)
	if err != nil {
		log.S.Error(
			"Failed to start listening for a new Redis pubsub channel",
			zap.Error(err),
		)
		return nil, err
	}
	r.mapping[channel] = goCh
	return goCh, nil
}

func (r *RedisPubSub) stopListening(ctx context.Context, channel string) {
	defer close(r.mapping[channel])
	defer delete(r.mapping, channel)
	err := r.pubsub.Unsubscribe(ctx, channel)
	if err != nil {
		log.S.Error(
			"Redis pub/sub provider was unable to unsubscribe from channel",
			zap.Error(err),
		)
	} else {
		log.S.Debug("Redis pub/sub provider unsubscribed from channel")
	}
}

func (r RedisPubSub) Listen() {
	for msg := range r.pubsub.Channel() {
		log.S.Debug("Got a new message from pubsub channel")
		goCh := r.mapping[msg.Channel]
		if goCh != nil {
			goCh <- msg
		} else {
			log.S.Error(
				"Received message from unknown channel",
				zap.String("channel", msg.Channel),
			)
		}
	}
}

// This function requires creating special context with cancel.
// You should always close context after required actions are made.
func (r RedisPubSub) Subscribe(
	logger *zap.SugaredLogger,
	ctx context.Context,
	channel string,
	handler func(message []byte),
) error {
	eventCh, err := r.startListening(ctx, channel)
	if err != nil {
		return err
	}
	go func() {
		defer r.stopListening(ctx, channel)
		for {
			select {
			case <-ctx.Done():
				return
			case message, opened := <-eventCh:
				log.S.Debug("Got message from event channel")
				if !opened {
					log.S.Debug("Redis pubsub channel is closed")
					return
				}
				handler([]byte(message.Payload))
			}
		}
	}()
	return nil
}

func (r RedisPubSub) Notify(
	ctx context.Context,
	requestId uuid.UUID,
) error {
	key := fmt.Sprintf(
		"%s:%s:%s",
		state.RedisPrefix,
		requestId,
		state.RedisResponsePostfix,
	)
	return r.client.Publish(ctx, key, "").Err()
}
