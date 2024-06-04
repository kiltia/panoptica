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
	Reason    *string          `json:"reason"`
	Context   *map[string]any  `json:"context"`
	ErrorRepr *string          `json:"error_repr"`
	Inner     []error          `json:"-"`
}

func (e *CrawlerError) Error() string {
	s := fmt.Sprintf(
		"crawler error, type: %q, code: %q",
		e.Type, e.Code,
	)
	if e.Reason != nil {
		s += fmt.Sprintf(", reason: %q", *e.Reason)
	}
	if e.Context != nil {
		s += fmt.Sprintf(", context: %+v", *e.Context)
	}
	if e.ErrorRepr != nil {
		s += fmt.Sprintf(", error repr: %q", *e.ErrorRepr)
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
// defined constructors for the specific scenario,
// or define a new one.
func New(
	etype etypes.ErrorType,
	code ecodes.ErrorCode,
	reason *string,
	context *map[string]any,
	errorRepr *string,
	inner ...error,
) *CrawlerError {
	return &CrawlerError{
		Type:      etype,
		Code:      code,
		Reason:    reason,
		Context:   context,
		ErrorRepr: errorRepr,
		Inner:     inner,
	}
}

// Base constructor for all network-related errors.
func NewNetworkError(
	code ecodes.ErrorCode,
	reason *string,
	context *map[string]any,
	errorRepr *string,
	inner ...error,
) *CrawlerError {
	return New(
		etypes.NetworkTransport,
		code,
		reason,
		context,
		errorRepr,
		inner...,
	)
}

// Constructor for address errors.
func NewAddressError(
	reason *string,
	context *map[string]any,
	errorRepr *string,
	inner ...error,
) *CrawlerError {
	return NewNetworkError(
		ecodes.AddressError,
		reason,
		context,
		errorRepr,
		inner...,
	)
}

// Constructor for network operation failure errors.
func NewNetworkOperationError(
	reason *string,
	context *map[string]any,
	errorRepr *string,
	inner ...error,
) *CrawlerError {
	return NewNetworkError(
		ecodes.NetworkOperationFailed,
		reason,
		context,
		errorRepr,
		inner...,
	)
}

// Constructor for DNS-related errors.
func NewDnsError(
	context *map[string]any,
	errorRepr *string,
	inner ...error,
) *CrawlerError {
	reason := "DNS name not found"
	return NewNetworkError(
		ecodes.DnsNotFound,
		&reason,
		context,
		errorRepr,
		inner...,
	)
}

// Constructor for "too many redirects" errors.
func NewTooManyRedirectsError(
	context *map[string]any,
	errorRepr *string,
	inner ...error,
) *CrawlerError {
	reason := fmt.Sprintf(
		"Max redirects limit of %d was reached",
		config.AppConfig.Fetcher.HeadlessConfig.MaxRedirects,
	)
	return NewNetworkError(
		ecodes.TooManyRedirects,
		&reason,
		context,
		errorRepr,
		inner...,
	)
}

// Base constructor for all content-related errors.
func NewContentError(
	code ecodes.ErrorCode,
	reason *string,
	context *map[string]any,
	errorRepr *string,
	inner ...error,
) *CrawlerError {
	return New(
		etypes.Content,
		code,
		reason,
		context,
		errorRepr,
		inner...,
	)
}

// Constructor for content decoding errors.
func NewContentDecodeError(
	context *map[string]any,
	errorRepr *string,
	inner ...error,
) *CrawlerError {
	r := "Could not decode site contents"
	return NewContentError(
		ecodes.DecodeError,
		&r,
		context,
		errorRepr,
		inner...,
	)
}

// Constructor for timeout errors. For example, when
// context were cancelled due to timeout.
func NewTimeoutError(
	code ecodes.ErrorCode,
	reason *string,
	context *map[string]any,
	errorRepr *string,
	inner ...error,
) *CrawlerError {
	return New(
		etypes.Timeout,
		code,
		reason,
		context,
		errorRepr,
		inner...,
	)
}

// Constructor for headless browser timeout errors.
func NewHeadlessTimeoutError(
	reason *string,
	context *map[string]any,
	errorRepr *string,
	inner ...error,
) *CrawlerError {
	return NewTimeoutError(
		ecodes.HeadlessTimeout,
		reason,
		context,
		errorRepr,
		inner...,
	)
}
