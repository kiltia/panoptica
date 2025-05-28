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
	StateProvider   RequestStateProvider
	PubSubProvider  PubSubProvider
	StorageProvider StorageProvider
	TaskExecutor    TaskExecutor
	WaitGroup       *sync.WaitGroup
	EventProvider   EventProvider
	Channels        ChannelState
	Config          *config.Config
}
