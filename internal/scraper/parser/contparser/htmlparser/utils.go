package htmlparser

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

func joinUrls(baseUrlStr string, urlStr string) (string, error) {
	baseURL, err := url.Parse(baseUrlStr)
	if err != nil {
		return "", fmt.Errorf(
			"URL parse error, url: %q, url type: Base, reason: %s",
			baseUrlStr, err.Error(),
		)
	}
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return "", fmt.Errorf(
			"URL parse error, url: %q, url type: Parsed, reason: %s",
			urlStr, err.Error(),
		)
	}
	resolvedURL := baseURL.ResolveReference(parsedURL).String()
	return resolvedURL, nil
}

func joinTexts(texts []string, sep string) *string {
	if len(texts) == 0 {
		return nil
	} else {
		text := strings.Join(texts, sep)
		return &text
	}
}

func getPathText(finalUrl string) string {
	parsedURL, _ := url.Parse(finalUrl)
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

	return urlString
}
