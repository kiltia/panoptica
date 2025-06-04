package errors

// Constructor for timeout  For example, when
// context were cancelled due to timeout.
func NewTimeoutError(
	code ErrorCode,
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return New(
		ErrorTypeTimeout,
		code,
		reason,
		false,
		false,
		debugInfo,
		inner...,
	)
}

// Constructor for simple fetcher operation timeout
func NewSimpleTimeoutError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return NewTimeoutError(
		ErrorCodeSimpleTimeout,
		reason,
		debugInfo,
		inner...,
	)
}

// Constructor for headless fetcher operation timeout
func NewHeadlessTimeoutError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return NewTimeoutError(
		ErrorCodeHeadlessTimeout,
		reason,
		debugInfo,
		inner...,
	)
}
