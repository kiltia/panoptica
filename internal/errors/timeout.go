package errors

// Constructor for timeout errors. For example, when
// context were cancelled due to timeout.
func NewTimeoutError(
	code ErrorCode,
	reason string,
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return New(
		ErrorTypeTimeout,
		code,
		reason,
		context,
		inner...,
	)
}

// Constructor for headless browser timeout errors.
func NewHeadlessTimeoutError(
	reason string,
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return NewTimeoutError(
		ErrorCodeHeadlessTimeout,
		reason,
		context,
		inner...,
	)
}
