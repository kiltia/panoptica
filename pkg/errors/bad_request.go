package errors

// Base constructor for all bad request errors.
func NewBadRequestError(
	code ErrorCode,
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return New(
		ErrorTypeBadRequest,
		code,
		reason,
		false,
		false,
		debugInfo,
		inner...,
	)
}
