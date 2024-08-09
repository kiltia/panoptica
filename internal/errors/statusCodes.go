package errors

import "fmt"

// Constructor for "unsuccessful status code" errors.
func NewBadStatusError(
	statusCode int16,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	reason := fmt.Sprintf(
		"%d not implemented",
		statusCode,
	)
	return New(
		ErrorTypeContent,
		ErrorBadStatusCode,
		reason,
		true,
		true,
		debugInfo,
		inner...,
	)
}
