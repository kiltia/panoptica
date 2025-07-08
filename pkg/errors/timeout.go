package errors

// Constructor for timeout  For example, when
// context were cancelled due to timeout.
func NewTimeoutError(
	code ErrorCode,
	reason string,
	debugInfo map[string]any,
	needHeadless bool,
	inner ...error,
) *ScraperError {
	return New(
		ErrorTypeTimeout,
		code,
		reason,
		false,
		needHeadless,
		debugInfo,
		inner...,
	)
}

// Constructor for simple fetcher operation timeout
func NewSimpleTimeoutError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	return NewTimeoutError(
		ErrorCodeSimpleTimeout,
		reason,
		debugInfo,
		true,
		inner...,
	)
}

// Constructor for headless fetcher operation timeout
func NewHeadlessTimeoutError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	return NewTimeoutError(
		ErrorCodeHeadlessTimeout,
		reason,
		debugInfo,
		false,
		inner...,
	)
}

// Constructor for headless fetcher operation timeout
func NewExecutorTimeoutError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	return NewTimeoutError(
		ErrorCodeHeadlessTimeout,
		reason,
		debugInfo,
		false,
		inner...,
	)
}

func NewEventProviderTimeoutError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	return NewTimeoutError(
		ErrorCodeEventProviderTimeout,
		reason,
		debugInfo,
		false,
		inner...,
	)
}
