package messaging

import (
	"time"

	"crawler/pkg/dto"

	"github.com/google/uuid"
)

type EventType string

const (
	EventTypeIncomingRequest EventType = "incoming_request"
	EventTypeCrawlerRequest  EventType = "crawler_request"
	EventTypeScraperResponse EventType = "crawler_response"
)

type ScraperResponseEvent struct {
	RequestId uuid.UUID `json:"request_id"`
	Domain    string    `json:"domain"`
}

type IncomingRequestEvent struct {
	RequestId  uuid.UUID                  `json:"request_id"`
	Domain     string                     `json:"-"`
	Request    dto.ExecutorRequest        `json:"request"`
	CallbackCh chan *dto.ExecutorResponse `json:"-"`
}

type ScraperRequestEvent struct {
	RequestId    uuid.UUID     `json:"request_id"`
	Domain       string        `json:"domain"`
	SimpleWait   time.Duration `json:"simple_wait"`
	HeadlessWait time.Duration `json:"headless_wait"`
}

func (r *ScraperRequestEvent) AddExternalData(
	external *IncomingRequestEvent,
) {
	*r = ScraperRequestEvent{
		RequestId: external.RequestId,
		Domain:    external.Domain,
	}
}
