package htmlparser

import (
	"fmt"
	"net/url"
	"strings"

	"crawler/pkg/errors"
	"crawler/pkg/urls"
)

func joinUrls(baseUrlStr string, urlStr string) (string, error) {
	baseURL, err := urls.ParseRawURL(baseUrlStr)
	if err != nil {
		return "", errors.New(
			errors.ErrorTypeBadRequest,
			fmt.Sprintf("URL parse error, url: %q, url type: Base", baseUrlStr),
			errors.WithErrorCode(errors.ErrorCodeInvalidUrl),
			errors.WithInner(err),
		)
	}
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return "", errors.New(
			errors.ErrorTypeBadRequest,
			fmt.Sprintf("URL parse error, url: %q, url type: Parsed", urlStr),
			errors.WithErrorCode(errors.ErrorCodeInvalidUrl),
			errors.WithInner(err),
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
