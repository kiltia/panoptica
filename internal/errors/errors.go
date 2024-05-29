package errors

import (
	"fmt"

	"crawler/internal/errors/ecodes"
	"crawler/internal/errors/etypes"
)

type CrawlerError struct {
	Type      etypes.ErrorType `json:"error_type"`
	Code      ecodes.ErrorCode `json:"code"`
	Reason    *string          `json:"reason"`
	Context   *map[string]any  `json:"context"`
	ErrorRepr *string          `json:"error_repr"`
}

func (e *CrawlerError) Error() string {
	s := fmt.Sprintf(
		"crawler error. type: %q, code: %q",
		e.Type, e.Code,
	)
	if e.Reason != nil {
		s += fmt.Sprintf(", reason: %q", *e.Reason)
	}
	if e.Context != nil {
		s += fmt.Sprintf(", context: %+v", *e.Context)
	}
	if e.ErrorRepr != nil {
		s += fmt.Sprintf(", error_repr: %q", *e.ErrorRepr)
	}
	return s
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
) *CrawlerError {
	return &CrawlerError{
		Type:      etype,
		Code:      code,
		Reason:    reason,
		Context:   context,
		ErrorRepr: errorRepr,
	}
}

// Base constructor for all network-related errors.
func NewNetworkError(
	code ecodes.ErrorCode,
	reason *string,
	context *map[string]any,
	errorRepr *string,
) *CrawlerError {
	return New(
		etypes.NetworkTransport,
		code,
		reason,
		context,
		errorRepr,
	)
}

// Constructor for address errors.
func NewAddressError(
	reason *string,
	context *map[string]any,
	errorRepr *string,
) *CrawlerError {
	return NewNetworkError(
		ecodes.AddressError,
		reason,
		context,
		errorRepr,
	)
}

// Constructor for network operation failure errors.
func NewNetworkOperationError(
	reason *string,
	context *map[string]any,
	errorRepr *string,
) *CrawlerError {
	return NewNetworkError(
		ecodes.NetworkOperationFailed,
		reason,
		context,
		errorRepr,
	)
}

// Constructor for network operation failure errors.
func NewAddressFailedError(
	reason *string,
	context *map[string]any,
	errorRepr *string,
) *CrawlerError {
	return NewNetworkError(
		ecodes.NetworkOperationFailed,
		reason,
		context,
		errorRepr,
	)
}

// Constructor for DNS-related errors.
func NewDnsError(
	context *map[string]any,
	errorRepr *string,
) *CrawlerError {
	reason := "DNS name not found"
	return NewNetworkError(
		ecodes.DnsNotFound,
		&reason,
		context,
		errorRepr,
	)
}

// Base constructor for all content-related errors.
func NewContentError(
	code ecodes.ErrorCode,
	reason *string,
	context *map[string]any,
	errorRepr *string,
) *CrawlerError {
	return New(
		etypes.Content,
		code,
		reason,
		context,
		errorRepr,
	)
}

// Constructor for content decoding errors.
func NewContentDecodeError(
	context *map[string]any,
	errorRepr *string,
) *CrawlerError {
	r := "Could not decode site contents"
	return NewContentError(
		ecodes.DecodeError,
		&r,
		context,
		errorRepr,
	)
}
