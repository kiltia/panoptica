package pubsub

import (
	"context"
	"fmt"
	"sync"

	"github.com/redis/go-redis/v9"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type RedisPubSub struct {
	client *redis.Client
	pubsub *redis.PubSub
	// TODO(nrydanov): replace with collections.SafeMap
	mapping sync.Map // string -> redis.Message
	init    sync.Once
}

func NewRedisPubSub(ctx context.Context, client *redis.Client) *RedisPubSub {
	return &RedisPubSub{
		client:  client,
		pubsub:  client.Subscribe(ctx),
		mapping: sync.Map{},
		init:    sync.Once{},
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
		return nil, fmt.Errorf(
			"failed to start listening for a new Redis pubsub channel: %w",
			err,
		)
	}
	r.mapping.Store(channel, goCh)
	return goCh, nil
}

func (r *RedisPubSub) stopListening(ctx context.Context, channel string) error {
	v, loaded := r.mapping.Load(channel)
	if !loaded {
		return fmt.Errorf(
			"redis pub/sub provider was unable to find channel during unsubscribe operation: %s",
			channel,
		)
	}
	defer close(v.(chan *redis.Message))
	defer r.mapping.Delete(channel)
	err := r.pubsub.Unsubscribe(ctx, channel)
	if err != nil {
		otelzap.S().Ctx(ctx).Errorw(
			"redis pub/sub provider was unable to unsubscribe from channel",
			"error", err,
		)
		return err
	} else {
		otelzap.L().Ctx(ctx).Debug("Redis pub/sub provider unsubscribed from channel")
	}

	return nil
}

func (r *RedisPubSub) Listen() error {
	for msg := range r.pubsub.Channel() {
		zap.L().Debug("Got a new message from pubsub channel")
		v, loaded := r.mapping.Load(msg.Channel)
		if !loaded {
			// Channel not found, continue to next message
			continue
		}
		goCh := v.(chan *redis.Message)

		if goCh != nil {
			goCh <- msg
		} else {
			return fmt.Errorf("go channel is in invalid state for channel %s", msg.Channel)
		}
	}

	return nil
}

// Subscribe in RedisPubSub creates new channel and starts listening for it,
// calling handler for each message.
// This function requires creating special context with cancel.
// You should always close context after required actions are made.
func (r *RedisPubSub) Subscribe(
	ctx context.Context,
	channel string,
	handler func(message []byte),
) error {
	eventCh, err := r.startListening(ctx, channel)
	if err != nil {
		return fmt.Errorf(
			"failed to start listening for a new Redis pubsub channel: %w",
			err,
		)
	} else {
		otelzap.S().Ctx(ctx).Debugw("Started listening Redis channel for request", "channel", channel)
	}
	go func() {
		defer func() {
			err := r.stopListening(ctx, channel)
			if err != nil {
				otelzap.S().Ctx(ctx).Errorw(
					"Error while stopping listening for a new Redis pubsub channel",
					"error", err,
				)
			}
		}()
		for {
			select {
			case <-ctx.Done():
				return
			case message, opened := <-eventCh:
				otelzap.L().Ctx(ctx).Debug("Got message from event channel")
				if !opened {
					otelzap.L().Ctx(ctx).Debug("Redis pubsub channel is closed")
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
	channel string,
	status string,
) error {
	return r.client.Publish(ctx, channel, status).Err()
}
