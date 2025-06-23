package errors

// Base constructor for all SSL-related
func NewSslError(
	code ErrorCode,
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	return New(
		ErrorTypeSsl,
		code,
		reason,
		true,
		false,
		debugInfo,
		inner...,
	)
}

// Constructor for all SSL certificate
//
// Basically, should be used, when a certificate is malformed.
func NewCertificateError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	return NewSslError(
		ErrorCodeCertificateError,
		reason,
		debugInfo,
		inner...,
	)
}
