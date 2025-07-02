package pubsub

import (
	"context"
	"errors"
	"sync"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type RedisPubSub struct {
	client *redis.Client
	pubsub *redis.PubSub
	// TODO(nrydanov): replace with collections.SafeMap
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
		zap.S().Errorw(
			"Failed to start listening for a new Redis pubsub channel",
			"error", err,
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
		zap.S().Errorw(
			msg,
			"channel", channel,
		)
		return errors.New(msg)
	}
	defer close(v.(chan *redis.Message))
	defer r.mapping.Delete(channel)
	err := r.pubsub.Unsubscribe(ctx, channel)
	if err != nil {
		zap.S().Error(
			"redis pub/sub provider was unable to unsubscribe from channel",
			"error", err,
		)
		return err
	} else {
		zap.S().Debug("Redis pub/sub provider unsubscribed from channel")
	}

	return nil
}

func (r *RedisPubSub) Listen(ctx context.Context) error {
	for msg := range r.pubsub.Channel() {
		zap.S().Debug("Got a new message from pubsub channel")
		v, loaded := r.mapping.Load(msg.Channel)
		if !loaded {
			errMsg := "redis pub/sub provider was unable to find channel during listening operation"
			zap.S().Error(
				errMsg,
				"channel", msg.Channel,
			)

			continue
		}
		goCh := v.(chan *redis.Message)

		if goCh != nil {
			goCh <- msg
		} else {
			errMsg := "go channel is in invalid state"
			zap.S().Error(
				errMsg,
				"channel", msg.Channel,
			)
			return errors.New(errMsg)
		}
	}

	return nil
}

// Subscribe in RedisPubSub creates new channel and starts listening for it,
// calling handler for each message.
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
		zap.S().Errorw(
			"Failed to start listening for a new Redis pubsub channel",
			"error", err,
		)
		return err
	} else {
		zap.S().Debugw("Started listening Redis channel for request", "channel", channel)
	}
	go func() {
		defer func() {
			err := r.stopListening(ctx, channel)
			if err != nil {
				zap.S().Errorw(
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
				zap.S().Debug("Got message from event channel")
				if !opened {
					zap.S().Debug("Redis pubsub channel is closed")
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
