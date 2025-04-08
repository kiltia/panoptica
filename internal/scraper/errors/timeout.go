package errors

import "crawler/pkg/errors"

// Constructor for timeout errors. For example, when
// context were cancelled due to timeout.
func NewTimeoutError(
	code errors.ErrorCode,
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return errors.New(
		ErrorTypeTimeout,
		code,
		reason,
		false,
		false,
		debugInfo,
		inner...,
	)
}

// Constructor for simple fetcher operation timeout errors.
func NewSimpleTimeoutError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return NewTimeoutError(
		ErrorCodeSimpleTimeout,
		reason,
		debugInfo,
		inner...,
	)
}

// Constructor for headless fetcher operation timeout errors.
func NewHeadlessTimeoutError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return NewTimeoutError(
		ErrorCodeHeadlessTimeout,
		reason,
		debugInfo,
		inner...,
	)
}
