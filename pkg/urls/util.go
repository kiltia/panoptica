// Package urls contains utility functions for working with URLs.
package urls

import (
	"fmt"
	"regexp"
	"strings"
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
