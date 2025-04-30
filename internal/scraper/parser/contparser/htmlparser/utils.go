package htmlparser

import (
	"fmt"
	"net/url"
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
