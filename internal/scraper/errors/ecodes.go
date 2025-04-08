package errors

import (
	"crawler/pkg/errors"
)

const (
	// type: Any
	ErrorCodeNone       errors.ErrorCode = ""
	ErrorCodeUnexpected errors.ErrorCode = "unexpected"

	// type: Content
	ErrorCodeDecodeError         errors.ErrorCode = "decode_error"
	ErrorCodeInvalidByte         errors.ErrorCode = "invalid_byte"
	ErrorCodeRobotsTxtParseError errors.ErrorCode = "robots_txt_parse_error"
	ErrorCodeDisallowed          errors.ErrorCode = "disallowed"
	ErrorCodeErrorStatus         errors.ErrorCode = "bad_status_code"
	ErrorCodeCloudflareBan       errors.ErrorCode = "cloudflare_ban"

	// type: Network
	ErrorCodeDnsNotFound           errors.ErrorCode = "dns_not_found"
	ErrorCodeNetOpFailed           errors.ErrorCode = "network_operation_failed"
	ErrorCodeAddressError          errors.ErrorCode = "address_error"
	ErrorCodeTooManyRedirects      errors.ErrorCode = "too_many_redirects"
	ErrorCodeStatusForbidden       errors.ErrorCode = "status_forbidden"
	ErrorCodeStatusTooManyRequests errors.ErrorCode = "status_too_many_requests"
	ErrorCodeBlockedByClient       errors.ErrorCode = "blocked_by_client"

	// type: Timeout
	ErrorCodeSimpleTimeout   errors.ErrorCode = "simple_timeout"
	ErrorCodeHeadlessTimeout errors.ErrorCode = "headless_timeout"

	// type: SSL
	ErrorCodeCertificateError errors.ErrorCode = "certificate_error"

	// type: Feature
	ErrorCodeHeadlessNotEnabled    errors.ErrorCode = "headless_not_enabled"
	ErrorCodeFeatureNotImplemented errors.ErrorCode = "feature_not_implemented"

	// type: BadRequest
	ErrorCodeInvalidUrl = "invalid_url"
)
