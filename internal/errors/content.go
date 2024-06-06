package errors

// Base constructor for all content-related errors.
func NewContentError(
	code ErrorCode,
	reason string,
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return New(
		ErrorTypeContent,
		code,
		reason,
		context,
		inner...,
	)
}

// Constructor for content decoding errors.
func NewContentDecodeError(
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return NewContentError(
		ErrorCodeDecodeError,
		"Could not decode site contents",
		context,
		inner...,
	)
}
