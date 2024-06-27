package errors

// Base constructor for all "feature not enabled" errors.
func NewFeatureNotEnabledError(
	ecode ErrorCode,
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return New(
		ErrorTypeFeature,
		ecode,
		reason,
		debugInfo,
		inner...,
	)
}

// Constructor the "headless not enabled" errors.
func NewHeadlessNotEnabledError(
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return NewFeatureNotEnabledError(
		ErrorCodeHeadlessNotEnabled,
		"Headless browser not enabled in the config",
		debugInfo,
		inner...,
	)
}
