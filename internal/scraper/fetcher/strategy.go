package fetcher

import (
	"crawler/pkg/models"
)

// Interface for all fetching strategies to implement.
type FetchStrategy interface {
	Do(
		url string,
		opts FetchOptions,
	) (models.FetcherResult, error)
}

type FetchOptions struct {
	Url                   string
	Strat                 models.HeadlessStrategy
	HeadlessRandomPercent int
	ForceRefresh          bool
	TraceId               string
	SkipRobotsCheck       bool
	UrlParser             models.ContentParserType
}
