// Package pubsub contains implementations of different pubsub providers.
package pubsub

import (
	"context"
	"errors"

	"crawler/pkg/collections"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

type InMemoryPubSub struct {
	mapping *collections.SafeMap[string, chan []byte]
}

func NewInMemoryPubSub() *InMemoryPubSub {
	return &InMemoryPubSub{
		mapping: collections.New[string, chan []byte](),
	}
}

func (r *InMemoryPubSub) Close() error {
	return nil
}

func (r *InMemoryPubSub) startListening(
	channel string,
) chan []byte {
	goCh := make(chan []byte)
	r.mapping.Set(channel, goCh)
	return goCh
}

func (r *InMemoryPubSub) stopListening(channel string) error {
	ch, ok := r.mapping.Get(channel)
	if !ok {
		return errors.New("channel not found")
	}

	close(ch)

	r.mapping.Delete(channel)
	return nil
}

// Listen is not implemented for InMemoryPubSub.
// NOTE(nrydanov): We don't special actions which initialize client here, so we can just return nil.
func (r *InMemoryPubSub) Listen() error {
	return nil
}

// Subscribe for InMemoryPubSub just creates new key to channel mapping.
// This function requires creating special context with cancel.
// You should always close context after required actions are made otherwise
// gourutine will be leaked.
func (r *InMemoryPubSub) Subscribe(
	ctx context.Context,
	channel string,
	handler func(message []byte),
) error {
	ch := r.startListening(channel)
	otelzap.S().Ctx(ctx).
		Debugw("Started listening for a new Redis pubsub channel", "channel", channel)
	go func() {
		defer func() {
			err := r.stopListening(channel)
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
			case message, opened := <-ch:
				otelzap.L().Ctx(ctx).Debug("Got message from event channel")
				if !opened {
					otelzap.L().Ctx(ctx).Debug("Redis pubsub channel is closed")
					return
				}
				handler([]byte(message))
			}
		}
	}()
	return nil
}

func (r *InMemoryPubSub) Notify(
	ctx context.Context,
	channel string,
	status string,
) error {
	ch, ok := r.mapping.Get(channel)
	if !ok {
		return errors.New("channel not found")
	}

	select {
	case <-ctx.Done():
		return errors.New("context canceled")
	case ch <- []byte(status):
		return nil
	default:
		return errors.New("channel is busy due to programming error")
	}
}
