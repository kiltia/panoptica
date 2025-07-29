// Package eventprovider contains implementations of different event providers.
package eventprovider

import (
	"time"

	"crawler/internal/executor/messaging"
	"crawler/pkg/errors"

	"go.uber.org/zap"
)

const EventProviderTimeout = time.Second * 120

type BareEventProvider struct {
	IncomingRequests chan messaging.IncomingRequestEvent
	ScraperRequests  chan messaging.ScraperRequestEvent
	ScraperResponses chan messaging.ScraperResponseEvent
}

func (p BareEventProvider) FireScraperResponse(
	l *zap.SugaredLogger,
	r messaging.ScraperResponseEvent,
) error {
	select {
	case p.ScraperResponses <- r:
		return nil
	// TODO(nrydanov): Maybe move it to configuration
	case <-time.After(EventProviderTimeout):
		l.Errorw(
			"Event provider can't send event to channel after timeout",
			"event",
			r,
		)
		return errors.New(
			errors.ErrorTypeComponent,
			"Event provider can't send event to channel after timeout",
			errors.WithErrorCode(errors.ErrorCodeEventProviderError),
		)
	}
}

func (p BareEventProvider) FireScraperRequest(
	l *zap.SugaredLogger,
	r messaging.ScraperRequestEvent,
) error {
	select {
	case p.ScraperRequests <- r:
		return nil
	// TODO(nrydanov): Maybe move it to configuration
	case <-time.After(EventProviderTimeout):
		l.Errorw(
			"Event provider can't send event to channel after timeout",
			"event",
			r,
		)
		return errors.New(
			errors.ErrorTypeComponent,
			"Event provider can't send event to channel after timeout",
			errors.WithErrorCode(errors.ErrorCodeEventProviderError),
		)
	}
}

func (p BareEventProvider) FireIncomingRequest(
	l *zap.SugaredLogger,
	r messaging.IncomingRequestEvent,
) error {
	select {
	case p.IncomingRequests <- r:
		return nil
	// TODO(nrydanov): Maybe move it to configuration
	case <-time.After(EventProviderTimeout):
		l.Errorw(
			"Event provider can't send event to channel after timeout",
			"event",
			r,
		)
		return errors.New(
			errors.ErrorTypeComponent,
			"Event provider can't send event to channel after timeout",
			errors.WithErrorCode(errors.ErrorCodeEventProviderError),
		)
	}
}
