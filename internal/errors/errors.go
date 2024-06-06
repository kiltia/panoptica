package errors

import (
	"fmt"

	"crawler/internal/config"
	"crawler/internal/errors/ecodes"
	"crawler/internal/errors/etypes"
)

type CrawlerError struct {
	Type      etypes.ErrorType `json:"error_type"`
	Code      ecodes.ErrorCode `json:"code"`
	Reason    string           `json:"reason"`
	Context   map[string]any   `json:"context"`
	ErrorRepr string           `json:"error_repr"`
	Inner     []error          `json:"-"`
}

func (e *CrawlerError) Error() string {
	s := fmt.Sprintf(
		"crawler error, type: %q, code: %q",
		e.Type, e.Code,
	)
	if e.Reason != "" {
		s += fmt.Sprintf(", reason: %q", e.Reason)
	}
	if e.Context != nil {
		s += fmt.Sprintf(", context: %+v", e.Context)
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

func (e *CrawlerError) Unwrap() []error {
	return e.Inner
}

// Constructor of the CrawlerError struct.
//
// It is recommended that you use one of the already
// defined constructors for your specific scenario,
// or define a new one.
func New(
	etype etypes.ErrorType,
	code ecodes.ErrorCode,
	reason string,
	context map[string]any,
	inner ...error,
) *CrawlerError {
	repr := ""
	delim := ""
	for _, err := range inner {
		repr += delim + err.Error()
		delim = "; "
	}
	return &CrawlerError{
		Type:      etype,
		Code:      code,
		Reason:    reason,
		Context:   context,
		ErrorRepr: repr,
		Inner:     inner,
	}
}

// Constructor for all unexpected errors.
//
// Should only be used when you cannot determine the error type.
func NewUnexpectedError(
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return New(
		etypes.Unexpected,
		ecodes.Unexpected,
		"",
		context,
		inner...,
	)
}

// Base constructor for all network-related errors.
func NewNetworkError(
	code ecodes.ErrorCode,
	reason string,
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return New(
		etypes.NetworkTransport,
		code,
		reason,
		context,
		inner...,
	)
}

// Constructor for address errors.
func NewAddressError(
	reason string,
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return NewNetworkError(
		ecodes.AddressError,
		reason,
		context,
		inner...,
	)
}

// Constructor for network operation failure errors.
func NewNetworkOperationError(
	reason string,
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return NewNetworkError(
		ecodes.NetworkOperationFailed,
		reason,
		context,
		inner...,
	)
}

// Constructor for DNS-related errors.
func NewDnsError(
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return NewNetworkError(
		ecodes.DnsNotFound,
		"DNS name not found",
		context,
		inner...,
	)
}

// Constructor for "too many redirects" errors.
func NewTooManyRedirectsError(
	context map[string]any,
	inner ...error,
) *CrawlerError {
	reason := fmt.Sprintf(
		"Max redirects limit of %d was reached",
		config.AppConfig.Fetcher.Headless.MaxRedirects,
	)
	return NewNetworkError(
		ecodes.TooManyRedirects,
		reason,
		context,
		inner...,
	)
}

// Base constructor for all content-related errors.
func NewContentError(
	code ecodes.ErrorCode,
	reason string,
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return New(
		etypes.Content,
		code,
		reason,
		context,
		inner...,
	)
}

// Constructor for content decoding errors.
func NewContentDecodeError(
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return NewContentError(
		ecodes.DecodeError,
		"Could not decode site contents",
		context,
		inner...,
	)
}

// Constructor for timeout errors. For example, when
// context were cancelled due to timeout.
func NewTimeoutError(
	code ecodes.ErrorCode,
	reason string,
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return New(
		etypes.Timeout,
		code,
		reason,
		context,
		inner...,
	)
}

// Constructor for headless browser timeout errors.
func NewHeadlessTimeoutError(
	reason string,
	context map[string]any,
	inner ...error,
) *CrawlerError {
	return NewTimeoutError(
		ecodes.HeadlessTimeout,
		reason,
		context,
		inner...,
	)
}
