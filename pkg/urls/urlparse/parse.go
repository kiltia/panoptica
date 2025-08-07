package urlparse

import (
	"errors"
	"net/url"
	"strings"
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
			return input, errors.New("missing host with http/https scheme")
		}
	default:
		return nil, errors.New("unexpected scheme")
	}

	return input, nil
}

func parseRel(input *url.URL) (*url.URL, error) {
	if !strings.HasPrefix(input.Path, "/") {
		if len(strings.Split(input.Path, ".")) < 2 {
			return input, errors.New("host without top-level domain")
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
		return nil, errors.New("parsing empty string")
	}
	parsedURL, err := url.Parse(input)
	if err != nil {
		return nil, err
	}

	if parsedURL.Scheme != "" {
		parsedURL, err = parseAbs(parsedURL)
		return parsedURL, err
	}

	if parsedURL.Host == "" && parsedURL.Path != "" {
		parsedURL, err = parseRel(parsedURL)
	}

	return parsedURL, err
}
