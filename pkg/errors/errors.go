// Package errors provides a set of business-level errors for the project.
package errors

import (
	"fmt"
	"net/http"
)

type ErrorType string

type ErrorCode string

// Default retryable mapping based on error types
var defaultRetryableByCode = map[ErrorCode]bool{
	ErrorCodeBadStatus:             true,
	ErrorCodeSimpleTimeout:         true,
	ErrorCodeHeadlessTimeout:       true,
	ErrorCodeNetOpFailed:           true,
	ErrorCodeStatusTooManyRequests: true,
}

var earlyStopByCode = map[ErrorCode]bool{
	ErrorCodeDnsNotFound:  true,
	ErrorCodeNetOpFailed:  true,
	ErrorCodeAddressError: true,
	ErrorCodeNone:         true,
}

// Default headless needed mapping based on error codes
var defaultHeadlessNeededByCodes = map[ErrorCode]bool{
	ErrorCodeCloudflareBan:   true,
	ErrorCodeDisallowed:      true,
	ErrorCodeStatusForbidden: true,
}

var ErrorTypeToStatusCode = map[ErrorType]int{
	ErrorTypeComponent:     http.StatusServiceUnavailable,
	ErrorTypeBadRequest:    http.StatusBadRequest,
	ErrorTypeFeature:       http.StatusBadRequest,
	ErrorTypeContent:       http.StatusOK,
	ErrorTypeNetwork:       http.StatusOK,
	ErrorTypeBadStatusCode: http.StatusOK,
}

const (
	ErrorTypeNone          ErrorType = ""
	ErrorTypeUnexpected    ErrorType = "unexpected"
	ErrorTypeComponent     ErrorType = "component"
	ErrorTypeNetwork       ErrorType = "network"
	ErrorTypeContent       ErrorType = "content"
	ErrorTypeFeature       ErrorType = "feature"
	ErrorTypeBadStatusCode ErrorType = "bad_status_code"
	ErrorTypeBadRequest    ErrorType = "bad_request"
)

const (
	ErrorCodeNone ErrorCode = ""

	// type: Component
	ErrorCodeEventProviderError ErrorCode = "event_provider_error"
	ErrorCodeTaskExecutorError  ErrorCode = "task_executor_error"
	ErrorCodeStateProviderError ErrorCode = "state_provider_error"
	ErrorCodeStorageError       ErrorCode = "storage_provider_error"
	ErrorCodePubsubError        ErrorCode = "pubsub_provider_error"
	ErrorCodeLLMError           ErrorCode = "llm_error"

	// type: Content
	ErrorCodeDecodeError         ErrorCode = "decode_error"
	ErrorCodeInvalidByte         ErrorCode = "invalid_byte"
	ErrorCodeRobotsTxtParseError ErrorCode = "robots_txt_parse_error"
	ErrorCodeDisallowed          ErrorCode = "disallowed"
	ErrorCodeBadStatus           ErrorCode = "bad_status_code"
	ErrorCodeCloudflareBan       ErrorCode = "cloudflare_ban"

	// type: Network
	ErrorCodeDnsNotFound           ErrorCode = "dns_not_found"
	ErrorCodeNetOpFailed           ErrorCode = "network_operation_failed"
	ErrorCodeAddressError          ErrorCode = "address_error"
	ErrorCodeTooManyRedirects      ErrorCode = "too_many_redirects"
	ErrorCodeStatusForbidden       ErrorCode = "status_forbidden"
	ErrorCodeStatusTooManyRequests ErrorCode = "status_too_many_requests"
	ErrorCodeBlockedByClient       ErrorCode = "blocked_by_client"

	// type: Timeout
	ErrorCodeSimpleTimeout   ErrorCode = "simple_timeout"
	ErrorCodeHeadlessTimeout ErrorCode = "headless_timeout"
	ErrorCodeExecutorTimeout ErrorCode = "executor_timeout"

	// type: SSL
	ErrorCodeCertificateError ErrorCode = "certificate_error"

	// type: BadRequest
	ErrorCodeInvalidUrl    ErrorCode = "invalid_url"
	ErrorCodeInvalidApiKey ErrorCode = "invalid_api_key"
	// feature-specific
	ErrorCodeHeadlessNotEnabled    ErrorCode = "headless_not_enabled"
	ErrorCodeFeatureNotImplemented ErrorCode = "feature_not_implemented"
	// TODO(nrydanov): Remove this... and current log level changing logic
	ErrorCodeLogLevelAlreadyChanged ErrorCode = "log_level_already_changed"
	ErrorCodeValidationError        ErrorCode = "validation_error"
)

type Opt func(*CrawlerError)

// A struct, which holds information about any error
// scraper might potentially produce.
type CrawlerError struct {
	Type           ErrorType      `json:"error_type"`
	Code           ErrorCode      `json:"code"`
	Reason         string         `json:"reason"`
	DebugInfo      map[string]any `json:"debug_info"` // NOTE(evgenymng): subject to change
	ErrorRepr      string         `json:"error_repr"`
	HeadlessNeeded bool           `json:"headless_needed"`
	Retryable      bool           `json:"retryable"`
	EarlyStop      bool           `json:"early_stop"`
	Inner          []error        `json:"-"`
}

func (e *CrawlerError) ToMap() map[string]any {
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
func (e *CrawlerError) Error() string {
	s := fmt.Sprintf(
		"crawler error, type: %q",
		e.Type,
	)
	if e.Code != "" {
		s += fmt.Sprintf(", code: %q", e.Code)
	}
	s += fmt.Sprintf(", retryable: %t", e.Retryable)
	if e.Reason != "" {
		s += fmt.Sprintf(", reason: %q", e.Reason)
	}
	if e.DebugInfo != nil {
		s += fmt.Sprintf(", debug info: %+v", e.DebugInfo)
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
func New(errorType ErrorType, reason string, opts ...Opt) *CrawlerError {
	ce := &CrawlerError{
		Type:   errorType,
		Reason: reason,
	}

	// Apply provided options (can override defaults)
	for _, o := range opts {
		o(ce)
	}

	if earlyStop, exists := earlyStopByCode[ce.Code]; exists {
		ce.EarlyStop = earlyStop
	}
	// Apply default retryable setting based on error type
	if retryable, exists := defaultRetryableByCode[ce.Code]; exists {
		ce.Retryable = retryable
	}

	ce.ErrorRepr = ce.Error()
	return ce
}

func WithErrorCode(code ErrorCode) Opt {
	return func(e *CrawlerError) {
		e.Code = code
		// Check if this error code requires headless mode
		if headlessNeeded, exists := defaultHeadlessNeededByCodes[code]; exists &&
			headlessNeeded {
			e.HeadlessNeeded = true
		}
	}
}

func WithReason(reason string) Opt {
	return func(e *CrawlerError) {
		e.Reason = reason
	}
}

func WithDebugInfo(debugInfo map[string]any) Opt {
	return func(e *CrawlerError) {
		e.DebugInfo = debugInfo
	}
}

func WithRetryable() Opt {
	return func(e *CrawlerError) {
		e.Retryable = true
	}
}

func WithEarlyStop() Opt {
	return func(e *CrawlerError) {
		e.EarlyStop = true
	}
}

func WithHeadlessNeeded() Opt {
	return func(e *CrawlerError) {
		e.HeadlessNeeded = true
	}
}

func WithInner(inner ...error) Opt {
	return func(e *CrawlerError) {
		e.Inner = inner
	}
}

func (e *CrawlerError) AddOpts(opts ...Opt) {
	for _, o := range opts {
		o(e)
	}
}
