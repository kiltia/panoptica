package v1routes

import (
	"net/url"
	"regexp"
	"strings"

	"crawler/internal/errors"
	"crawler/internal/fetcher"
	"crawler/internal/log"
	"crawler/internal/state"
)

var urlRegex = regexp.MustCompile(
	`^(?:https?://)?(?:[^/.\s]+\.)*[^/.\s]+\.[^/.\s]+(?:/[^/\s]+)*/?$`,
)

func ValidateUrl(originalUrl string, l log.LogObject) error {
	if !urlRegex.MatchString(originalUrl) {
		msg := "URL does not pass validation"
		log.S.Warn(msg, l.Add("url", originalUrl))
		return errors.NewBadRequestError(
			errors.ErrorCodeInvalidUrl,
			msg,
			nil,
		)
	}

	return nil
}

func fetchData(
	opts fetcher.FetchOptions,
	l log.LogObject,
) (
	data fetcher.FetchData,
	triedOptions []string,
	err error,
) {

	err = ValidateUrl(opts.Url, l)
	if err != nil {
		return data, triedOptions, err
	}

	tryUrls, variants, err := GetUrlsToTry(opts.Url)
	if err != nil {
		return data, triedOptions, err
	}
	for i, tryUrl := range tryUrls {
		triedOptions = append(triedOptions, variants[i])
		data, err = state.AppState.Fetcher.Fetch(tryUrl, opts, l)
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
func getUrlsToTry(origUrl string) (
	urlsToTry []string,
	variants []string,
	err error,
) {
	pairs := []urlVariant{
		{"http", ""},
		{"http", "www."},
		{"https", ""},
		{"https", "www."},
	}
	parsedUrl, err := url.Parse(origUrl)
	if err != nil {
		return nil, nil, err
	}

	if !parsedUrl.IsAbs() {
		parsedUrl, err = url.Parse("http://" + origUrl)
		if err != nil {
			return nil, nil, err
		}
	}

	urlsToTry = append(urlsToTry, parsedUrl.String())
	host := parsedUrl.Host
	if strings.HasPrefix(parsedUrl.Host, "www.") {
		host = strings.TrimPrefix(host, "www.")
		pairs = removePair(pairs, parsedUrl.Scheme, "www.")
	} else {
		pairs = removePair(pairs, parsedUrl.Scheme, "")
	}
	for _, pair := range pairs {
		currentUrl := *parsedUrl
		currentUrl.Scheme = pair.Scheme
		currentUrl.Host = pair.Prefix + host
		urlsToTry = append(urlsToTry, currentUrl.String())
	}

	variants = append(variants, "original")
	for _, pair := range pairs {
		variants = append(variants, pair.Scheme+"_"+pair.Prefix)
	}
	return urlsToTry, variants, nil
}
