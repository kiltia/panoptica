package errors

import (
	"fmt"
)

// Constructor for "unsuccessful status code"
func NewSiteErrorStatusError(
	statusCode int16,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	reason := fmt.Sprintf(
		"Got %d status code",
		statusCode,
	)
	return New(
		ErrorTypeContent,
		ErrorCodeatus,
		reason,
		true,
		true,
		debugInfo,
		inner...,
	)
}
