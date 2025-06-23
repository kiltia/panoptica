package errors

import (
	"fmt"
)

type ErrorType string

type ErrorCode string

// A struct, which holds information about any error
// this crawler might potentially produce.
type ScraperError struct {
	Type           ErrorType      `json:"error_type"`
	Code           ErrorCode      `json:"code"`
	Reason         string         `json:"reason"`
	DebugInfo      map[string]any `json:"context"` // NOTE(evgenymng): subject to change
	ErrorRepr      string         `json:"error_repr"`
	HeadlessNeeded bool           `json:"headless_needed"`
	Retryable      bool           `json:"retryable"`
	Inner          []error        `json:"-"`
}

func (e ScraperError) ToMap() map[string]any {
	result := make(map[string]any)
	result["error_type"] = e.Type
	result["code"] = e.Code
	result["reason"] = e.Reason
	result["context"] = e.DebugInfo
	result["error_repr"] = e.ErrorRepr
	result["headless_needed"] = e.HeadlessNeeded
	result["retryable"] = e.Retryable
	return result
}

// Implement the [error] interface.
func (e *ScraperError) Error() string {
	s := fmt.Sprintf(
		"crawler error, type: %q, code: %q, retryable: %T",
		e.Type, e.Code, e.Retryable,
	)
	if e.Reason != "" {
		s += fmt.Sprintf(", reason: %q", e.Reason)
	}
	if e.DebugInfo != nil {
		s += fmt.Sprintf(", debug info: %+v", e.DebugInfo)
	}
	if e.ErrorRepr != "" {
		s += fmt.Sprintf(", error repr: %q", e.ErrorRepr)
	}
	if e.Inner != nil {
		s += ", caused by"
		delim := ": "
		for _, ie := range e.Inner {
			s += delim + ie.Error()
			delim = "; "
		}
	}
	return s
}

// Implement the [error] interface.
func (e *ScraperError) Unwrap() []error {
	return e.Inner
}

// Constructor of the CrawlerError type.
//
// It is recommended that you use one of the already
// defined constructors for your specific scenario,
// or define a new one.
func New(
	etype ErrorType,
	code ErrorCode,
	reason string,
	retryable bool,
	needHeadless bool,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	repr := ""
	delim := ""
	for _, err := range inner {
		repr += delim + err.Error()
		delim = "; "
	}
	return &ScraperError{
		Type:           etype,
		Code:           code,
		Reason:         reason,
		DebugInfo:      debugInfo,
		ErrorRepr:      repr,
		Retryable:      retryable,
		HeadlessNeeded: needHeadless,
		Inner:          inner,
	}
}
