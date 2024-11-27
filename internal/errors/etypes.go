package errors

import (
	"encoding/json"
	"fmt"
)

// Type of a business-related error.
type ErrorType int16

const (
	ErrorTypeNone ErrorType = iota
	ErrorTypeUnexpected
	ErrorTypeFeature
	ErrorTypeNetworkTransport
	ErrorTypeTimeout
	ErrorTypeContent
	ErrorTypeStatusCode
	ErrorTypeSsl
    ErrorTypeBadRequest
)

var errorTypeToString = map[ErrorType]string{
	ErrorTypeNone:             "",
	ErrorTypeUnexpected:       "unexpected",
	ErrorTypeFeature:          "feature",
	ErrorTypeNetworkTransport: "network/transport",
	ErrorTypeContent:          "content",
	ErrorTypeStatusCode:       "status_code",
	ErrorTypeTimeout:          "timeout",
	ErrorTypeSsl:              "ssl",
    ErrorTypeBadRequest:       "bad_request",
}

var stringToErrorType = map[string]ErrorType{
	"":                  ErrorTypeNone,
	"network/transport": ErrorTypeNetworkTransport,
	"feature":           ErrorTypeFeature,
	"content":           ErrorTypeContent,
	"timeout":           ErrorTypeTimeout,
	"unexpected":        ErrorTypeUnexpected,
	"ssl":               ErrorTypeSsl,
	"status_code":       ErrorTypeStatusCode,
    "bad_request":       ErrorTypeBadRequest,
}

// Implement the [fmt.Stringer] interface.
func (e ErrorType) String() string {
	if s, ok := errorTypeToString[e]; ok {
		return s
	}
	return fmt.Sprintf("unknown_error_type_%d", e)
}

// Implement the [json.Marshaler] interface.
func (e ErrorType) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.String())
}

// Implement the [json.Unmarshaler] interface.
func (e *ErrorType) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if v, ok := stringToErrorType[s]; ok {
		*e = v
		return nil
	}
	return fmt.Errorf("unknown error type: %s", s)
}
