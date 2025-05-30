package handlers

import (
	"context"
	"fmt"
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
		msg := "URL does not pass validation"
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

	tryUrls, variants, err := GetUrlsToTry(opts.Url)
	if err != nil {
		return data, triedOptions, err
	}
	for i, tryUrl := range tryUrls {
		triedOptions = append(triedOptions, variants[i])
		data, err = state.AppState.Fetcher.Fetch(ctx, tryUrl, opts)
		if err == nil {
			break
		} else if cerr, ok := err.(*errors.CrawlerError); ok && !cerr.Retryable {
			break
		}
	}
	return data, triedOptions, err
}

type urlVariant struct {
	Scheme string
	Prefix string
}

// Tries different variants of an [origUrl]:
// different schemas, w/ and w/o "www" prefix.
func GetUrlsToTry(origUrl string) (
	urlsToTry []string,
	variants []string,
	err error,
) {
	var pairs []urlVariant

	parsedUrl, err := url.Parse(origUrl)
	if err != nil {
		return nil, nil, err
	}

	host := parsedUrl.Host

	if parsedUrl.Scheme == "" {
		pairs = []urlVariant{
			{"http", ""},
			{"http", "www."},
			{"https", ""},
			{"https", "www."},
		}
	} else {
		if strings.HasPrefix(parsedUrl.Host, "www.") {
			pairs = []urlVariant{
				{parsedUrl.Scheme, "www."},
			}
			host = strings.TrimPrefix(host, "www.")
		} else {
			pairs = []urlVariant{
				{parsedUrl.Scheme, ""},
			}
		}
	}

	for _, pair := range pairs {
		url := fmt.Sprintf(
			"%s://%s%s%s/",
			pair.Scheme,
			pair.Prefix,
			host,
			parsedUrl.Path,
		)
		urlsToTry = append(urlsToTry, url)
		variants = append(variants, pair.Scheme+"_"+pair.Prefix)
	}

	return urlsToTry, variants, nil
}
