// Package urls contains utility functions for working with URLs.
package urls

import (
	"fmt"
	"regexp"
	"strings"

	"crawler/pkg/urls/urlparse"
)

func getPathText(finalURL string) (string, error) {
	parsedURL, err := ParseRawURL(finalURL)
	if err != nil {
		return "", err
	}
	urlString := fmt.Sprintf(
		"%s %s %s",
		parsedURL.Path,
		parsedURL.RawQuery,
		parsedURL.Fragment,
	)

	nonWordCharRegex := regexp.MustCompile(`[\W_]+`)
	urlString = nonWordCharRegex.ReplaceAllString(urlString, " ")

	spaceRegex := regexp.MustCompile(`\s+`)
	urlString = spaceRegex.ReplaceAllString(urlString, " ")

	urlString = strings.TrimSpace(urlString)

	return urlString, nil
}

func JoinURLs(rawBaseURL string, rawRelURL string) (string, error) {
	baseURL, err := ParseRawURL(rawBaseURL)
	if err != nil {
		return "", fmt.Errorf(
			"URL parse error, url: %q, url type: Base: %w",
			rawBaseURL,
			err,
		)
	}
	parsedURL, err := urlparse.Parse(rawRelURL)
	if err != nil {
		return "", fmt.Errorf(
			"URL parse error, url: %q, url type: Parsed: %w",
			rawRelURL,
			err,
		)
	}
	resolvedURL := baseURL.ResolveReference(parsedURL).String()
	return resolvedURL, nil
}
