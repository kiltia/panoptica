package urls

import (
	"crawler/pkg/dto"
	"crawler/pkg/errors"
	"net/url"
	"regexp"
	"strings"

	"github.com/temoto/robotstxt"
	"go.uber.org/zap"
)

func ExtractUsefulUrls(originUrl *url.URL, urls []dto.ScrapedUrl) []string {
	filtered := make(map[string]struct{}, len(urls))
	for _, url := range urls {
		if url.IsUseful(*originUrl) {
			filtered[url.FinalUrl] = struct{}{}
		}
	}

	result := make([]string, 0, len(filtered))
	for key := range filtered {
		result = append(result, key)
	}
	return result
}

func RemoveUnallowedUrls(urls []string, g *robotstxt.Group) []string {
	filtered := make(map[string]struct{}, len(urls))
	for _, url := range urls {
		if g.Test(url) {
			filtered[url] = struct{}{}
		}
	}

	result := make([]string, 0, len(filtered))
	for key := range filtered {
		result = append(result, key)
	}
	return result
}

func GetDomain(input string) (string, error) {
	if !strings.Contains(input, "://") {
		input = "http://" + input
	}
	parsedUrl, err := url.Parse(input)
	if err != nil {
		zap.S().Errorw("Error while parsing URL", "error", err)
		return "", err
	}
	if parsedUrl.Scheme == "" {
		parsedUrl.Host = strings.Split(input, "/")[0]
	}

	return parsedUrl.Host, nil
}

var urlRegex = regexp.MustCompile(
	`^(?:https?://)?(?:[^/.\s]+\.)*[^/.\s]+\.[^/.\s]+(?:/[^/\s]+)*/?$`,
)

func ValidateUrl(originalUrl string) error {
	if !urlRegex.MatchString(originalUrl) {
		msg := "URL does not pass basic validation"
		zap.S().Warn(msg)
		return errors.NewBadRequestError(
			errors.ErrorCodeInvalidUrl,
			msg,
			nil,
		)
	}

	return nil
}
