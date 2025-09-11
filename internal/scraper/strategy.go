package scraper

import (
	"crawler/pkg/scraper"
)

// Interface for all fetching strategies to implement.
type FetchStrategy interface {
	Do(
		url string,
		opts scraper.FetchOptions,
	) (scraper.FetcherResult, error)
}
