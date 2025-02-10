package errors

import (
	"encoding/json"
	"fmt"
)

// Error code representation.
type ErrorCode int16

const (
	// type: Any
	ErrorCodeNone ErrorCode = iota
	ErrorCodeUnexpected

	// type: Content
	ErrorCodeDecodeError
	ErrorCodeInvalidByte
	ErrorCodeRobotsTxtParseError
	ErrorCodeDisallowed
	ErrorCodeErrorStatus
	ErrorCodeCloudflareBan

	// type: Network
	ErrorCodeDnsNotFound
	ErrorCodeNetOpFailed
	ErrorCodeAddressError
	ErrorCodeTooManyRedirects
	ErrorCodeStatusForbidden
	ErrorCodeStatusTooManyRequests
	ErrorCodeBlockedByClient

	// type: Timeout
	ErrorCodeSimpleTimeout
	ErrorCodeHeadlessTimeout

	// type: SSL
	ErrorCodeCertificateError

	// type: Feature
	ErrorCodeHeadlessNotEnabled
	ErrorCodeFeatureNotImplemented

	// type: BadRequest
	ErrorCodeInvalidUrl
)

var errorCodeToString = map[ErrorCode]string{
	ErrorCodeNone:                  "",
	ErrorCodeUnexpected:            "unexpected",
	ErrorCodeDecodeError:           "decode_error",
	ErrorCodeInvalidByte:           "invalid_byte",
	ErrorCodeRobotsTxtParseError:   "robots_txt_parse_error",
	ErrorCodeDisallowed:            "disallowed",
	ErrorCodeDnsNotFound:           "dns_not_found",
	ErrorCodeNetOpFailed:           "network_operation_failed",
	ErrorCodeAddressError:          "address_error",
	ErrorCodeTooManyRedirects:      "too_many_redirects",
	ErrorCodeErrorStatus:           "bad_status_code",
	ErrorCodeCloudflareBan:         "cloudflare_ban",
	ErrorCodeSimpleTimeout:         "simple_timeout",
	ErrorCodeHeadlessTimeout:       "headless_timeout",
	ErrorCodeCertificateError:      "certificate_error",
	ErrorCodeHeadlessNotEnabled:    "headless_not_enabled",
	ErrorCodeFeatureNotImplemented: "feature_not_implemented",
	ErrorCodeInvalidUrl:            "invalid_url",
	ErrorCodeBlockedByClient:       "blocked_by_client",
}

var stringToErrorCode = map[string]ErrorCode{
	"":                         ErrorCodeNone,
	"unexpected":               ErrorCodeUnexpected,
	"decode_error":             ErrorCodeDecodeError,
	"invalid_byte":             ErrorCodeInvalidByte,
	"robots_txt_parse_error":   ErrorCodeRobotsTxtParseError,
	"disallowed":               ErrorCodeDisallowed,
	"dns_not_found":            ErrorCodeDnsNotFound,
	"network_operation_failed": ErrorCodeNetOpFailed,
	"address_error":            ErrorCodeAddressError,
	"too_many_redirects":       ErrorCodeTooManyRedirects,
	"site_error_status":        ErrorCodeErrorStatus,
	"cloudflare_ban":           ErrorCodeCloudflareBan,
	"simple_timeout":           ErrorCodeSimpleTimeout,
	"headless_timeout":         ErrorCodeHeadlessTimeout,
	"ssl_mismatch":             ErrorCodeCertificateError,
	"headless_not_enabled":     ErrorCodeHeadlessNotEnabled,
	"feature_not_implemented":  ErrorCodeFeatureNotImplemented,
	"blocked_by_client":        ErrorCodeBlockedByClient,
}

// Implement the [fmt.Stringer] interface.
func (e ErrorCode) String() string {
	if s, ok := errorCodeToString[e]; ok {
		return s
	}
	return fmt.Sprintf("unknown_error_code_%d", e)
}

// Implement the [json.Marshaler] interface.
func (e ErrorCode) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.String())
}

// Implement the [json.Unmarshaler] interface.
func (e *ErrorCode) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if v, ok := stringToErrorCode[s]; ok {
		*e = v
		return nil
	}
	return fmt.Errorf("unknown error code: %s", s)
}
