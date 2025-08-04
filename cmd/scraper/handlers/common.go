package handlers

import (
	"context"
	"net/url"
	"strings"

	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/state"
	"crawler/pkg/errors"
	"crawler/pkg/models"
	"crawler/pkg/urls/urlparse"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func fetchData(
	ctx context.Context,
	opts fetcher.FetchOptions,
) (
	data models.FetcherResult,
	triedOptions []string,
	err error,
) {
	parsedURL, err := urlparse.Parse(opts.Url)
	if err != nil {
		return data, triedOptions, err
	}

	urlOptions, err := GetUrlOptions(parsedURL)
	if err != nil {
		return data, triedOptions, err
	}
	otelzap.S().Ctx(ctx).Debugw("URL variants", "variants", urlOptions)
	for _, tryURL := range urlOptions {
		triedOptions = append(triedOptions, tryURL.String())
		data, err = state.AppState.Fetcher.Fetch(ctx, tryURL.String(), opts)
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
func GetUrlOptions(parsedUrl *url.URL) (
	urlsToTry []url.URL,
	err error,
) {
	host := parsedUrl.Host

	var schemes []string
	if parsedUrl.Scheme == "" {
		schemes = []string{"https", "http"}
	} else {
		schemes = []string{parsedUrl.Scheme}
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
			parsedUrl.Scheme = scheme
			parsedUrl.Host = hostPrefix + host
			urlOptions = append(urlOptions, *parsedUrl)
		}
	}

	return urlOptions, nil
}
