package handlers

import (
	"context"
	"net/url"
	"strings"

	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/state"
	"crawler/pkg/errors"
	"crawler/pkg/models"
	"crawler/pkg/urls"

	"go.uber.org/zap"
)

func fetchData(
	ctx context.Context,
	opts fetcher.FetchOptions,
) (
	data models.FetcherResult,
	triedOptions []string,
	err error,
) {
	valErr := urls.ValidateURL(opts.Url)
	if valErr != nil {
		return data, triedOptions, err
	}

	parsedURL, err := urls.ParseRawURL(opts.Url)
	if err != nil {
		return data, triedOptions, err
	}

	urlOptions, err := GetUrlOptions(parsedURL)
	if err != nil {
		return data, triedOptions, err
	}
	zap.S().Debugw("URL variants", "variants", urlOptions)
	for _, tryURL := range urlOptions {
		triedOptions = append(triedOptions, tryURL.String())
		data, err = state.AppState.Fetcher.Fetch(ctx, tryURL.String(), opts)
		if err == nil {
			break
		} else if cerr, ok := err.(*errors.CrawlerError); ok && !cerr.Retryable {
			break
		}
	}
	return data, triedOptions, err
}

// Tries different variants of an [origUrl]:
// different schemas, w/ and w/o "www" prefix.
func GetUrlOptions(parsedUrl *url.URL) (
	urlsToTry []url.URL,
	err error,
) {
	host := parsedUrl.Host

	var schemes []string
	if parsedUrl.Scheme == "" {
		schemes = []string{"http", "https"}
	} else {
		schemes = []string{parsedUrl.Scheme}
	}

	var hostPrefixes []string
	if strings.HasPrefix(host, "www.") {
		host = strings.TrimPrefix(host, "www.")
		hostPrefixes = []string{"www."}
	} else {
		hostPrefixes = []string{"", "www."}
	}

	var urlOptions []url.URL
	for _, scheme := range schemes {
		for _, hostPrefix := range hostPrefixes {
			urlOptions = append(urlOptions, url.URL{
				Scheme: scheme,
				Host:   hostPrefix + host,
				Path:   parsedUrl.Path,
			})
		}
	}

	return urlOptions, nil
}
