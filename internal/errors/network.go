package errors

import (
	"fmt"

	"crawler/internal/config"
)

// Base constructor for all network-related errors.
func NewNetworkError(
	code ErrorCode,
	reason string,
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return New(
		ErrorTypeNetworkTransport,
		code,
		reason,
		context,
		inner...,
	)
}

// Constructor for address errors.
func NewAddressError(
	reason string,
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return NewNetworkError(
		ErrorCodeAddressError,
		reason,
		context,
		inner...,
	)
}

// Constructor for network operation failure errors.
func NewNetworkOperationError(
	reason string,
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return NewNetworkError(
		ErrorCodeNetOpFailed,
		reason,
		context,
		inner...,
	)
}

// Constructor for DNS-related errors.
func NewDnsError(
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return NewNetworkError(
		ErrorCodeDnsNotFound,
		"DNS name not found",
		context,
		inner...,
	)
}

// Constructor for "too many redirects" errors.
func NewTooManyRedirectsError(
	context map[string]any,
	inner ...error,
) *CrawlerError {
	reason := fmt.Sprintf(
		"Max redirects limit of %d was reached",
		config.AppConfig.Fetcher.Headless.MaxRedirects,
	)
	return NewNetworkError(
		ErrorCodeTooManyRedirects,
		reason,
		context,
		inner...,
	)
}
