package fetcher

import (
	"crawler/internal/fetcher/cache"
	"crawler/internal/parser/contparser"
)

// Interface for all fetching strategies to implement.
type FetchStrategy interface {
	Do(url string, opts FetchOptions) (FetchData, *cache.CacheResponse, error)
}

type FetchOptions struct {
	Url                   string
	Strat                 HeadlessStrategy
	HeadlessRandomPercent int
	ForceRefresh          bool
	Tag                   string
	TraceId               string
	SkipRobotsCheck       bool
	UrlParser             contparser.ContentParserType
}

type HeadlessStrategy string

const (
	HeadlessStrategyFalse  HeadlessStrategy = "false"
	HeadlessStrategyTrue   HeadlessStrategy = "true"
	HeadlessStrategySmart  HeadlessStrategy = "smart"
	HeadlessStrategyRandom HeadlessStrategy = "random"
)
