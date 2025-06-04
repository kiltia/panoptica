package errors

import (
	"fmt"
)

// Base constructor for all feature-related
func NewFeatureError(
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
		false,
		debugInfo,
		inner...,
	)
}

// Constructor for the "headless not enabled"
func NewHeadlessNotEnabledError(
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return NewFeatureError(
		ErrorCodeHeadlessNotEnabled,
		"Headless browser not enabled in the config",
		debugInfo,
		inner...,
	)
}

// Constructor for the "not implemented"
func NewNotImplementedError(
	featureName string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	reason := fmt.Sprintf(
		"%s not implemented",
		featureName,
	)
	return NewFeatureError(
		ErrorCodeFeatureNotImplemented,
		reason,
		debugInfo,
		inner...,
	)
}
