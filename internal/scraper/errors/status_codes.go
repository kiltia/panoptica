package errors

import (
	"fmt"

	"crawler/pkg/errors"
)

// Constructor for "unsuccessful status code" errors.
func NewSiteErrorStatusError(
	statusCode int16,
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	reason := fmt.Sprintf(
		"Got %d status code",
		statusCode,
	)
	return errors.New(
		ErrorTypeContent,
		ErrorCodeErrorStatus,
		reason,
		true,
		true,
		debugInfo,
		inner...,
	)
}
