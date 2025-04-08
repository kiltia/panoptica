package fetcher

import (
	"crawler/pkg/dto"
	"crawler/pkg/enum"
)

// Interface for all fetching strategies to implement.
type FetchStrategy interface {
	Do(
		url string,
		opts FetchOptions,
	) (dto.FetcherResult, error)
}

type FetchOptions struct {
	Url                   string
	Strat                 enum.HeadlessStrategy
	HeadlessRandomPercent int
	ForceRefresh          bool
	TraceId               string
	SkipRobotsCheck       bool
	UrlParser             enum.ContentParserType
}
