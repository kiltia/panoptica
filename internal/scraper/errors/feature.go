package errors

import (
	"fmt"

	"crawler/pkg/errors"
)

// Base constructor for all feature-related errors.
func NewFeatureError(
	ecode errors.ErrorCode,
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return errors.New(
		ErrorTypeFeature,
		ecode,
		reason,
		false,
		false,
		debugInfo,
		inner...,
	)
}

// Constructor for the "headless not enabled" errors.
func NewHeadlessNotEnabledError(
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return NewFeatureError(
		ErrorCodeHeadlessNotEnabled,
		"Headless browser not enabled in the config",
		debugInfo,
		inner...,
	)
}

// Constructor for the "not implemented" errors.
func NewNotImplementedError(
	featureName string,
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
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
