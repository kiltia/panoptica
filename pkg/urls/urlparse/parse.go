// Package urlparse contains extended version of url.Parse that meets our needs.
//
// You can find more about differences between url.Parse and this package
// in parse_test.go
package urlparse

import (
	"errors"
	"net/url"
	"strings"
)

var (
	ErrParsingEmpty = errors.New("parsing empty string")
	ErrMissingHost  = errors.New(
		"missing host with http/https scheme",
	)
	ErrHostWithoutTopLevelDomain = errors.New("host without top-level domain")
)

func parseAbs(input *url.URL) (*url.URL, error) {
	if strings.Contains(input.Scheme, ".") && input.Host == "" {
		newURL, err := url.Parse("http://" + input.String())
		if err != nil {
			return nil, err
		}
		newURL.Scheme = ""
		return newURL, nil
	}
	switch input.Scheme {
	case "http", "https":
		if input.Host == "" {
			return input, ErrMissingHost
		}
	default:
		return input, nil
	}

	return input, nil
}

func parseRel(input *url.URL) (*url.URL, error) {
	if !strings.HasPrefix(input.Path, "/") {
		if len(strings.Split(input.Path, ".")) < 2 {
			return input, ErrHostWithoutTopLevelDomain
		}
		newURL, err := url.Parse("http://" + input.String())
		if err != nil {
			return nil, err
		}
		newURL.Scheme = ""
		return newURL, nil
	}
	return input, nil
}

func Parse(input string) (*url.URL, error) {
	if input == "" {
		return nil, ErrParsingEmpty
	}
	parsedURL, err := url.Parse(input)
	if err != nil {
		return nil, err
	}
	defer func() {
		parsedURL.Path = "/"
	}()

	if parsedURL.Scheme != "" {
		return parseAbs(parsedURL)
	}

	if parsedURL.Host == "" && parsedURL.Path != "" {
		parsedURL, err = parseRel(parsedURL)
	}

	return parsedURL, err
}
