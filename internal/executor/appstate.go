package executor

type ChannelState struct {
	IncomingRequests chan *IncomingRequestEvent
	CrawlerRequests  chan *ScraperRequestEvent
	ScraperResponses chan *ScraperResponseEvent
}
