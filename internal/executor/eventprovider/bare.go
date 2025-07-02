// Package eventprovider contains implementations of different event providers.
package eventprovider

import (
	"crawler/internal/executor/messaging"

	"go.uber.org/zap"
)

type BareEventProvider struct {
	IncomingRequests chan messaging.IncomingRequestEvent
	ScraperRequests  chan messaging.ScraperRequestEvent
	ScraperResponses chan messaging.ScraperResponseEvent
}

func (p BareEventProvider) FireScraperResponse(
	_ *zap.SugaredLogger,
	r messaging.ScraperResponseEvent,
) error {
	p.ScraperResponses <- r
	return nil
}

func (p BareEventProvider) FireScraperRequest(
	_ *zap.SugaredLogger,
	r messaging.ScraperRequestEvent,
) error {
	p.ScraperRequests <- r
	return nil
}

func (p BareEventProvider) FireIncomingRequest(
	_ *zap.SugaredLogger,
	r messaging.IncomingRequestEvent,
) error {
	p.IncomingRequests <- r
	return nil
}
