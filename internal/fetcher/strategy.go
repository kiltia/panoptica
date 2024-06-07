package fetcher

type FetchStrategy interface {
	Do(url string) (FetchData, error)
}

// TODO(evgenymng): as int8
type HeadlessStrategy string

const (
	HeadlessStrategyFalse  HeadlessStrategy = "false"
	HeadlessStrategyTrue   HeadlessStrategy = "true"
	HeadlessStrategySmart  HeadlessStrategy = "smart"
	HeadlessStrategyRandom HeadlessStrategy = "random"
)
