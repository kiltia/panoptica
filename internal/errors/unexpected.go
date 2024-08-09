package errors

// Base constructor for all unexpected errors.
//
// Should only be used when you cannot determine the error type.
// The alternative is to define a new error type.
func NewUnexpectedError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return New(
		ErrorTypeUnexpected,
		ErrorCodeUnexpected,
		reason,
		false,
		false,
		debugInfo,
		inner...,
	)
}
