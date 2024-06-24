package fetcher

import (
	"encoding/json"
	"fmt"

	"crawler/internal/fetcher/cache"
)

// Interface for all fetching strategies to implement.
type FetchStrategy interface {
	Do(url string, opts FetchOptions) (FetchData, *cache.CacheResponse, error)
}

type FetchOptions struct {
	Strat                 HeadlessStrategy
	HeadlessRandomPercent int
	ForceRefresh          bool
	Tag                   string
	TraceId               string
	SkipRobotsCheck       bool
}

type HeadlessStrategy int8

const (
	HeadlessStrategyFalse HeadlessStrategy = iota
	HeadlessStrategyTrue
	HeadlessStrategySmart
	HeadlessStrategyRandom
)

var hsToString = map[HeadlessStrategy]string{
	HeadlessStrategyFalse:  "false",
	HeadlessStrategyTrue:   "true",
	HeadlessStrategySmart:  "smart",
	HeadlessStrategyRandom: "random",
}

var stringToHs = map[string]HeadlessStrategy{
	"false":  HeadlessStrategyFalse,
	"true":   HeadlessStrategyTrue,
	"smart":  HeadlessStrategySmart,
	"random": HeadlessStrategyRandom,
}

// Implement [fmt.Stringer] interface.
func (hs HeadlessStrategy) String() string {
	str, ok := hsToString[hs]
	if !ok {
		return fmt.Sprintf("unknown_headless_strategy_%d", hs)
	}
	return str
}

// Implement [json.Marshaler] interface.
func (hs HeadlessStrategy) MarshalJSON() ([]byte, error) {
	return json.Marshal(hs.String())
}

// Implement [json.Unmarshaler] interface.
func (hs *HeadlessStrategy) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	value, ok := stringToHs[str]
	if ok {
		*hs = value
		return nil
	}

	return fmt.Errorf("unknown headless strategy: %s", str)
}
