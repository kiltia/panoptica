package errors

import "fmt"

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
		false,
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

// Constructor the "headless not enabled" errors.
func NewNotImplementedError(
	featureName string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	reason := fmt.Sprintf(
		"%s not implemented",
		featureName,
	)
	return NewFeatureNotEnabledError(
		ErrorCodeHeadlessNotEnabled,
		reason,
		debugInfo,
		inner...,
	)
}
