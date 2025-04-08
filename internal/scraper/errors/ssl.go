package errors

import "crawler/pkg/errors"

// Base constructor for all SSL-related errors.
func NewSslError(
	code errors.ErrorCode,
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return errors.New(
		ErrorTypeSsl,
		code,
		reason,
		true,
		false,
		debugInfo,
		inner...,
	)
}

// Constructor for all SSL certificate errors.
//
// Basically, should be used, when a certificate is malformed.
func NewCertificateError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return NewSslError(
		ErrorCodeCertificateError,
		reason,
		debugInfo,
		inner...,
	)
}
