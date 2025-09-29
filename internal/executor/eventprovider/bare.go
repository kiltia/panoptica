// Package eventprovider contains implementations of different event providers.
package eventprovider

import (
	"context"
	"sync"
	"time"

	"crawler/internal/executor/eventprocessing"
	"crawler/internal/executor/messaging"
	"crawler/pkg/errors"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

const EventProviderTimeout = time.Second * 5

type BareEventProvider struct {
	IncomingRequests chan messaging.IncomingRequestEvent
	ScraperRequests  chan messaging.ScraperRequestEvent
	ScraperResponses chan messaging.ScraperResponseEvent
}

func (p BareEventProvider) Fire(
	ctx context.Context,
	event messaging.Event,
) error {
	timeout := time.After(EventProviderTimeout)

	switch e := event.(type) {
	case *messaging.ScraperResponseEvent:
		select {
		case p.ScraperResponses <- *e:
			return nil
		case <-timeout:
		}
	case *messaging.ScraperRequestEvent:
		select {
		case p.ScraperRequests <- *e:
			return nil
		case <-timeout:
		}
	case *messaging.IncomingRequestEvent:
		select {
		case p.IncomingRequests <- *e:
			return nil
		case <-timeout:
		}
	default:
		return errors.New(
			errors.ErrorTypeComponent,
			"Unknown event type",
			errors.WithErrorCode(errors.ErrorCodeEventProviderError),
		)
	}

	otelzap.S().Ctx(ctx).Errorw(
		"Event provider can't send event to channel after timeout",
		"event", event,
	)
	return errors.New(
		errors.ErrorTypeComponent,
		"Event provider can't send event to channel after timeout",
		errors.WithErrorCode(errors.ErrorCodeEventProviderError),
	)
}

func (p BareEventProvider) StartMessageRelay(
	ctx context.Context,
	channels *eventprocessing.ChannelState,
	wg *sync.WaitGroup,
) error {
	// BareEventProvider doesn't need message relay workers
	// It uses channels directly
	return nil
}
