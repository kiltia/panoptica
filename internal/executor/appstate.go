package internal

import (
	"sync"

	"crawler/internal/executor/config"
)

type ChannelState struct {
	IncomingRequests chan *IncomingRequestEvent
	CrawlerRequests  chan *CrawlerRequestEvent
	CrawlerResponses chan *CrawlerResponseEvent
}

type AppState struct {
	EventProcessor *EventProcessor
	WaitGroup      *sync.WaitGroup
	Channels       ChannelState
	Config         *config.Config
}
