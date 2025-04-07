package errors

import (
	"fmt"
)

type ErrorType string

type ErrorCode string

// A struct, which holds information about any error
// this crawler might potentially produce.
type CrawlerError struct {
	Type         ErrorType      `json:"error_type"`
	Code         ErrorCode      `json:"code"`
	Reason       string         `json:"reason"`
	DebugInfo    map[string]any `json:"context"` // NOTE(evgenymng): subject to change
	ErrorRepr    string         `json:"error_repr"`
	NeedHeadless bool           `json:"-"`
	Retryable    bool           `json:"-"`
	Inner        []error        `json:"-"`
}

// Implement the [error] interface.
func (e *CrawlerError) Error() string {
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
func (e *CrawlerError) Unwrap() []error {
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
) *CrawlerError {
	repr := ""
	delim := ""
	for _, err := range inner {
		repr += delim + err.Error()
		delim = "; "
	}
	return &CrawlerError{
		Type:         etype,
		Code:         code,
		Reason:       reason,
		DebugInfo:    debugInfo,
		ErrorRepr:    repr,
		Retryable:    retryable,
		NeedHeadless: needHeadless,
		Inner:        inner,
	}
}
