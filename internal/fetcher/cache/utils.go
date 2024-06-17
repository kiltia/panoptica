package cache

import (
	"net/url"
	"strings"
)

func getCacheKey(rawUrl string) (string, error) {
	parsedURL, err := url.Parse(rawUrl)
	if err != nil {
		return "", err
	}

	host := parsedURL.Hostname()
	path := parsedURL.Path

	if strings.HasSuffix(path, "/") {
		path += "_"
	}

	if parsedURL.RawQuery != "" {
		path += "?" + url.QueryEscape(parsedURL.RawQuery)
	}

	scheme := parsedURL.Scheme + "_"

	finalKey := scheme + host + path
	finalKey += ".jbin.gz"

	return finalKey, nil
}
