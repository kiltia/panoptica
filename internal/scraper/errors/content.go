package errors

import "crawler/pkg/errors"

// Base constructor for all content-related errors.
func NewContentError(
	code errors.ErrorCode,
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return errors.New(
		ErrorTypeContent,
		code,
		reason,
		false,
		true,
		debugInfo,
		inner...,
	)
}

// Constructor for content decoding errors.
func NewContentDecodeError(
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return NewContentError(
		ErrorCodeDecodeError,
		"Could not decode site contents",
		debugInfo,
		inner...,
	)
}

// Constructor for "invalid byte" errors.
func NewInvalidByteError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return NewContentError(
		ErrorCodeInvalidByte,
		reason,
		debugInfo,
		inner...,
	)
}

// Constructor for [robots.txt] parse errors.
func NewRobotsTxtParseError(
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return NewContentError(
		ErrorCodeRobotsTxtParseError,
		"failed to parse robots.txt (maybe the file is malformed, "+
			"or the response status code isn't 2XX)",
		debugInfo,
		inner...,
	)
}

// Constructor for situations, when [robots.txt] has banned
// the crawler from accessing a URI.
func NewDisallowedError(
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return NewContentError(
		ErrorCodeDisallowed,
		"URI is disallowed in robots.txt",
		debugInfo,
		inner...,
	)
}

// Constructor for situations, when Cloudflare bans a fetcher request.
func NewCloudflareBanError(
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return NewContentError(
		ErrorCodeCloudflareBan,
		"Client has been banned by Cloudflare",
		debugInfo,
		inner...,
	)
}
