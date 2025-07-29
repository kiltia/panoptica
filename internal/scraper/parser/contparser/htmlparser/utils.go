package htmlparser

import (
	"fmt"
	"net/url"
	"strings"

	"crawler/pkg/urls"
)

func joinUrls(baseUrlStr string, urlStr string) (string, error) {
	baseURL, err := urls.ParseRawURL(baseUrlStr)
	if err != nil {
		return "", fmt.Errorf(
			"URL parse error, url: %q, url type: Base: %w",
			baseUrlStr,
			err,
		)
	}
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return "", fmt.Errorf(
			"URL parse error, url: %q, url type: Parsed: %w",
			urlStr,
			err,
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
