package errors

import (
	"fmt"

	"crawler/internal/scraper/config"
)

// Base constructor for all network-related errors.
func NewNetworkError(
	code ErrorCode,
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return New(
		ErrorTypeNetworkTransport,
		code,
		reason,
		true,
		false,
		debugInfo,
		inner...,
	)
}

// Constructor for address errors.
func NewAddressError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return NewNetworkError(
		ErrorCodeAddressError,
		reason,
		debugInfo,
		inner...,
	)
}

// Constructor for network operation failure errors.
func NewNetworkOperationError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return NewNetworkError(
		ErrorCodeNetOpFailed,
		reason,
		debugInfo,
		inner...,
	)
}

// Constructor for DNS-related errors.
func NewDnsError(
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return NewNetworkError(
		ErrorCodeDnsNotFound,
		"DNS name not found",
		debugInfo,
		inner...,
	)
}

// Constructor for "too many redirects" errors.
func NewTooManyRedirectsError(
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	reason := fmt.Sprintf(
		"Max redirects limit of %d was reached",
		config.C.Fetcher.Headless.MaxRedirects,
	)
	return New(
		ErrorTypeNetworkTransport,
		ErrorCodeTooManyRedirects,
		reason,
		false,
		false,
		debugInfo,
		inner...,
	)
}

// Constructor for "sinkhole redirect" errors.
func NewBlackListRedirectError(
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return NewNetworkError(
		ErrorCodeTooManyRedirects,
		"Cite redirect on domain from blacklist",
		debugInfo,
		inner...,
	)
}

func NewBlockedByClientError(
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return NewNetworkError(
		ErrorCodeBlockedByClient,
		"Blocked by headless client",
		debugInfo,
		inner...,
	)
}
