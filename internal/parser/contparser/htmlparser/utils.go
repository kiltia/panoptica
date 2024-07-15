package htmlparser

import (
	"net/url"
	"strings"
)

func joinUrls(baseUrlStr string, urlStr string) (string, *UrlParseError) {
	baseURL, err := url.Parse(baseUrlStr)
	if err != nil {
		return "", &UrlParseError{baseUrlStr, UrlTypeBase, err.Error()}
	}
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return "", &UrlParseError{urlStr, UrlTypeParsed, err.Error()}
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
