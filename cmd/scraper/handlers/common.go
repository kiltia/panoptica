package handlers

import (
	"context"
	"net/url"
	"regexp"
	"strings"

	serr "crawler/internal/scraper/errors"
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/state"
	"crawler/pkg/dto"
	"crawler/pkg/errors"

	"go.uber.org/zap"
)

var urlRegex = regexp.MustCompile(
	`^(?:https?://)?(?:[^/.\s]+\.)*[^/.\s]+\.[^/.\s]+(?:/[^/\s]+)*/?$`,
)

func ValidateUrl(originalUrl string) error {
	if !urlRegex.MatchString(originalUrl) {
		msg := "URL does not pass basic validation"
		zap.S().Warn(msg)
		return serr.NewBadRequestError(
			serr.ErrorCodeInvalidUrl,
			msg,
			nil,
		)
	}

	return nil
}

func fetchData(
	ctx context.Context,
	opts fetcher.FetchOptions,
) (
	data dto.FetcherResult,
	triedOptions []string,
	err error,
) {
	err = ValidateUrl(opts.Url)
	if err != nil {
		return data, triedOptions, err
	}

	parsedUrl, err := url.ParseRequestURI(opts.Url)
	if err != nil {
		parsedUrl, err = url.ParseRequestURI("http://" + opts.Url)
		if err != nil {
			return data, triedOptions, err
		}
		parsedUrl.Scheme = ""
	}

	urlOptions, err := GetUrlOptions(parsedUrl)
	if err != nil {
		return data, triedOptions, err
	}
	zap.S().Debugw("URL variants", "variants", urlOptions)
	for _, tryUrl := range urlOptions {
		triedOptions = append(triedOptions, tryUrl.String())
		data, err = state.AppState.Fetcher.Fetch(ctx, tryUrl.String(), opts)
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
