package errors

import (
	"encoding/json"
	"fmt"
)

// Error code representation.
type ErrorCode int16

const (
	// type: Any
	ErrorCodeUnexpected ErrorCode = iota

	// type: Content
	ErrorCodeDecodeError // GO: ochen

	// type: Network
	ErrorCodeDnsNotFound
	ErrorCodeNetOpFailed
	ErrorCodeAddressError
	ErrorCodeTooManyRedirects

	// type: Timeout
	ErrorCodeHeadlessTimeout
)

var errorCodeToString = map[ErrorCode]string{
	ErrorCodeUnexpected:       "unexpected",
	ErrorCodeDecodeError:      "decode_error",
	ErrorCodeDnsNotFound:      "dns_not_found",
	ErrorCodeNetOpFailed:      "network_operation_failed",
	ErrorCodeAddressError:     "address_error",
	ErrorCodeTooManyRedirects: "too_many_redirects",
	ErrorCodeHeadlessTimeout:  "headless_timeout",
}

var stringToErrorCode = map[string]ErrorCode{
	"unexpected":               ErrorCodeUnexpected,
	"decode_error":             ErrorCodeDecodeError,
	"dns_not_found":            ErrorCodeDnsNotFound,
	"network_operation_failed": ErrorCodeNetOpFailed,
	"address_error":            ErrorCodeAddressError,
	"too_many_redirects":       ErrorCodeTooManyRedirects,
	"headless_timeout":         ErrorCodeHeadlessTimeout,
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
