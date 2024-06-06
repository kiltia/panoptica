package contparser

import (
	"net/url"
	"strings"
)

func joinUrl(baseURLStr, urlStr string) (*string, *UrlParseError) {
	baseURL, err := url.Parse(baseURLStr)
	if err != nil {
		return nil, NewUrlParseError(err, baseURLStr, BASE)
	}
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return nil, NewUrlParseError(err, urlStr, PARSED)
	}
	resolvedURL := baseURL.ResolveReference(parsedURL).String()
	return &resolvedURL, nil
}

func joinTexts(texts []string, sep string) *string {
	if len(texts) == 0 {
		return nil
	} else {
		text := strings.Join(texts, sep)
		return &text
	}
}
