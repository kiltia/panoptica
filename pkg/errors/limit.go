package errors

func NewLimitError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return New(
		ErrorTypeLimit,
		ErrorCodeStatusTooManyRequests,
		reason,
		false,
		true,
		debugInfo,
		inner...,
	)
}
