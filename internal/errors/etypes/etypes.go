package etypes

import (
	"encoding/json"
	"fmt"
)

// Type of a business-related error.
type ErrorType int16

const (
	NetworkTransport ErrorType = iota
	Timeout
	Content
)

var errorTypeToString = map[ErrorType]string{
	NetworkTransport: "network/transport",
	Content:          "content",
	Timeout:          "timeout",
}

var stringToErrorType = map[string]ErrorType{
	"network/transport": NetworkTransport,
	"content":           Content,
	"timeout":           Timeout,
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
