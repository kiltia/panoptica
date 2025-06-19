package urls

import (
	"regexp"

	"crawler/pkg/errors"

	"go.uber.org/zap"
)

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
