// Package handlers provides handler function for the Scraper service.
package handlers

import (
	"context"

	"crawler/internal/scraper/state"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"
	"crawler/pkg/urls/urlparse"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func fetchData(
	ctx context.Context,
	opts scraper.FetchOptions,
) (
	data scraper.FetcherResult,
	triedOptions []string,
	err error,
) {
	parsedURL, err := urlparse.Parse(opts.URL)
	if err != nil {
		return data, triedOptions, err
	}

	urlOptions, err := urls.GetURLOptions(parsedURL)
	if err != nil {
		return data, triedOptions, err
	}
	otelzap.S().Ctx(ctx).Debugw("URL variants", "variants", urlOptions)
	for _, tryURL := range urlOptions {
		triedOptions = append(triedOptions, tryURL.String())
		data, err = state.AppState.Scraper.Fetch(ctx, &tryURL, opts)
		if err == nil {
			break
		}
	}
	return data, triedOptions, err
}
