package ecodes

import (
	"encoding/json"
	"fmt"
)

// Error code representation.
type ErrorCode int16

const (
	// type: Any
	Unexpected ErrorCode = iota

	// type: Content
	DecodeError

	// type: Network
	DnsNotFound
	NetworkOperationFailed
	AddressError
	TooManyRedirects

	// type: Timeout
	HeadlessTimeout
)

var errorCodeToString = map[ErrorCode]string{
	Unexpected:             "unexpected",
	DecodeError:            "decode_error",
	DnsNotFound:            "dns_not_found",
	NetworkOperationFailed: "network_operation_failed",
	AddressError:           "address_error",
	TooManyRedirects:       "too_many_redirects",
	HeadlessTimeout:        "headless_timeout",
}

var stringToErrorCode = map[string]ErrorCode{
	"unexpected":               Unexpected,
	"decode_error":             DecodeError,
	"dns_not_found":            DnsNotFound,
	"network_operation_failed": NetworkOperationFailed,
	"address_error":            AddressError,
	"too_many_redirects":       TooManyRedirects,
	"headless_timeout":         HeadlessTimeout,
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
