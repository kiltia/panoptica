package pubsub

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"crawler/internal/executor/state"
	"crawler/pkg/log"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type RedisPubSub struct {
	client  *redis.Client
	pubsub  *redis.PubSub
	mapping sync.Map // string -> redis.Message
}

func NewRedisPubSub(ctx context.Context, client *redis.Client) *RedisPubSub {
	return &RedisPubSub{
		client:  client,
		pubsub:  client.Subscribe(ctx),
		mapping: sync.Map{},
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
		log.S.Errorw(
			"Failed to start listening for a new Redis pubsub channel",
			zap.Error(err),
		)
		return nil, err
	}
	r.mapping.Store(channel, goCh)
	return goCh, nil
}

func (r *RedisPubSub) stopListening(ctx context.Context, channel string) error {
	v, loaded := r.mapping.Load(channel)
	if !loaded {
		msg := "redis pub/sub provider was unable to find channel during unsubscribe operation"
		log.S.Errorw(
			msg,
			zap.String("channel", channel),
		)
		return errors.New(msg)
	}
	defer close(v.(chan *redis.Message))
	defer r.mapping.Delete(channel)
	err := r.pubsub.Unsubscribe(ctx, channel)
	if err != nil {
		log.S.Errorw(
			"redis pub/sub provider was unable to unsubscribe from channel",
			zap.Error(err),
		)
		return err
	} else {
		log.S.Debug("Redis pub/sub provider unsubscribed from channel")
	}

	return nil
}

func (r *RedisPubSub) Listen() error {
	for msg := range r.pubsub.Channel() {
		log.S.Debug("Got a new message from pubsub channel")
		v, loaded := r.mapping.Load(msg.Channel)
		if !loaded {
			errMsg := "redis pub/sub provider was unable to find channel during unsubscribe operation"
			log.S.Errorw(
				errMsg,
				zap.String("channel", errMsg),
			)

			return errors.New(errMsg)
		}
		goCh := v.(chan *redis.Message)

		if goCh != nil {
			goCh <- msg
		} else {
			errMsg := "unable to find go channel for a given Redis pubsub channel"
			log.S.Errorw(
				errMsg,
				"channel", msg.Channel,
			)
			return errors.New(errMsg)
		}
	}

	return nil
}

// This function requires creating special context with cancel.
// You should always close context after required actions are made.
func (r *RedisPubSub) Subscribe(
	logger *zap.SugaredLogger,
	ctx context.Context,
	channel string,
	handler func(message []byte),
) error {
	eventCh, err := r.startListening(ctx, channel)
	if err != nil {
		log.S.Debugw("Failed to start listening for a new Redis pubsub channel", zap.Error(err))
		return err
	} else {
		log.S.Debugw("Started listening Redis channel for request", zap.String("channel", channel))
	}
	go func() {
		defer func() {
			err := r.stopListening(ctx, channel)
			if err != nil {
				log.S.Errorw(
					"Error while stopping listening for a new Redis pubsub channel",
					zap.Error(err),
				)
			}
		}()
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

func (r *RedisPubSub) Notify(
	ctx context.Context,
	requestId uuid.UUID,
	status string,
) error {
	key := fmt.Sprintf(
		"%s:%s:%s",
		state.RedisPrefix,
		requestId,
		state.RedisResponsePostfix,
	)
	return r.client.Publish(ctx, key, status).Err()
}
