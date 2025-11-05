// Package messaging contains different event types and utility functions for them.
package messaging

import (
	"context"
	"time"

	"crawler/pkg/executor"

	"github.com/google/uuid"
)

type EventType string

const (
	EventTypeIncomingRequest EventType = "incoming_request"
	EventTypeScraperRequest  EventType = "crawler_request"
	EventTypeScraperResponse EventType = "crawler_response"
)

type Event interface {
	GetBase() *BaseEvent
}

type BaseEvent struct {
	RequestID uuid.UUID `json:"request_id"`
	Domain    string    `json:"domain"`
	// This context is passed from RPC handler to ensure resource release
	// when context is cancelled.
	// It breaks a bit idea of using some external event provider as this
	// won't be available in event provider.
	Context context.Context `json:"-"`
}

func (b *BaseEvent) GetBase() *BaseEvent {
	return b
}

type ScraperResponseEvent struct {
	BaseEvent
}

type IncomingRequestEvent struct {
	BaseEvent
	Request    executor.Request               `json:"request"`
	CallbackCh chan executor.ExecutorResponse `json:"-"`
}

type ScraperRequestEvent struct {
	BaseEvent
	SimpleWait   time.Duration `json:"simple_wait"`
	HeadlessWait time.Duration `json:"headless_wait"`
}

func (r *ScraperRequestEvent) AddExternalData(
	external IncomingRequestEvent,
) {
	r.BaseEvent = external.BaseEvent
}

type ChannelState struct {
	IncomingRequests chan IncomingRequestEvent
	ScraperRequests  chan ScraperRequestEvent
	ScraperResponses chan ScraperResponseEvent
}
