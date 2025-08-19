// Package handlers provides handler function for the Scraper service.
package handlers

import (
	"context"
	"net/url"
	"strings"

	"crawler/internal/scraper"
	"crawler/internal/scraper/state"
	"crawler/pkg/errors"
	"crawler/pkg/models"
	"crawler/pkg/urls/urlparse"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func fetchData(
	ctx context.Context,
	opts scraper.FetchOptions,
) (
	data models.FetcherResult,
	triedOptions []string,
	err error,
) {
	parsedURL, err := urlparse.Parse(opts.Url)
	if err != nil {
		return data, triedOptions, err
	}

	urlOptions, err := getUrlOptions(parsedURL)
	if err != nil {
		return data, triedOptions, err
	}
	otelzap.S().Ctx(ctx).Debugw("URL variants", "variants", urlOptions)
	for _, tryURL := range urlOptions {
		triedOptions = append(triedOptions, tryURL.String())
		data, err = state.AppState.Scraper.Fetch(ctx, &tryURL, opts)
		if err == nil {
			break
		} else if cerr, ok := err.(*errors.CrawlerError); ok && cerr.EarlyStop {
			break
		}
	}
	return data, triedOptions, err
}

// Tries different variants of an [origUrl]:
// different schemas, w/ and w/o "www" prefix.
func getUrlOptions(parsedURL *url.URL) (
	urlsToTry []url.URL,
	err error,
) {
	host := parsedURL.Host

	var schemes []string
	if parsedURL.Scheme == "" {
		schemes = []string{"https", "http"}
	} else {
		schemes = []string{parsedURL.Scheme}
	}

	var hostPrefixes []string
	if after, trimmed := strings.CutPrefix(host, "www."); trimmed {
		host = after
		hostPrefixes = []string{"www."}
	} else {
		hostPrefixes = []string{"", "www."}
	}

	var urlOptions []url.URL
	for _, scheme := range schemes {
		for _, hostPrefix := range hostPrefixes {
			parsedURL.Scheme = scheme
			parsedURL.Host = hostPrefix + host
			urlOptions = append(urlOptions, *parsedURL)
		}
	}

	return urlOptions, nil
}
