package fetcher

import "crawler/internal/scraper/parser"

// Interface for all fetching strategies to implement.
type FetchStrategy interface {
	Do(
		url string,
		opts FetchOptions,
	) (FetchData, error)
}

type FetchOptions struct {
	Url                   string
	Strat                 HeadlessStrategy
	HeadlessRandomPercent int
	ForceRefresh          bool
	TraceId               string
	SkipRobotsCheck       bool
	UrlParser             parser.ContentParserType
}

type HeadlessStrategy string

const (
	HeadlessStrategyFalse  HeadlessStrategy = "false"
	HeadlessStrategyTrue   HeadlessStrategy = "true"
	HeadlessStrategySmart  HeadlessStrategy = "smart"
	HeadlessStrategyRandom HeadlessStrategy = "random"
)
