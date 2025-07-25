package urls

import (
	"regexp"

	"crawler/pkg/errors"

	"go.uber.org/zap"
)

var urlRegex = regexp.MustCompile(
	`^(?:https?://)?(?:[^/.\s]+\.)*[^/.\s]+\.[^/.\s]+(?:/[^/\s]+)*/?$`,
)

// ValidateURL validates URL by regex match. This is required as urls.Parse()
// doesn't always work as expected and pass wrong URLs to the fetcher.
func ValidateURL(originalURL string) *errors.CrawlerError {
	if !urlRegex.MatchString(originalURL) {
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
