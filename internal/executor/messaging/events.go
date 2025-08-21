// Package messaging contains different event types and utility functions for them.
package messaging

import (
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

type ScraperResponseEvent struct {
	RequestID uuid.UUID `json:"request_id"`
	Domain    string    `json:"domain"`
}

type IncomingRequestEvent struct {
	RequestID  uuid.UUID                      `json:"request_id"`
	Domain     string                         `json:"-"`
	Request    executor.Request               `json:"request"`
	CallbackCh chan executor.ExecutorResponse `json:"-"`
}

type ScraperRequestEvent struct {
	RequestID    uuid.UUID     `json:"request_id"`
	Domain       string        `json:"domain"`
	SimpleWait   time.Duration `json:"simple_wait"`
	HeadlessWait time.Duration `json:"headless_wait"`
}

func (r *ScraperRequestEvent) AddExternalData(
	external IncomingRequestEvent,
) {
	*r = ScraperRequestEvent{
		RequestID: external.RequestID,
		Domain:    external.Domain,
	}
}

// Event is a union type for all possible events
type Event interface {
	isEvent()
}

func (ScraperResponseEvent) isEvent() {}
func (IncomingRequestEvent) isEvent() {}
func (ScraperRequestEvent) isEvent()  {}
