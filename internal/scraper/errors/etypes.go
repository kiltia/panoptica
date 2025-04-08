package errors

import (
	"crawler/pkg/errors"
)

const (
	ErrorTypeNone             errors.ErrorType = ""
	ErrorTypeUnexpected       errors.ErrorType = "unexpected"
	ErrorTypeFeature          errors.ErrorType = "feature"
	ErrorTypeNetworkTransport errors.ErrorType = "network/transport"
	ErrorTypeTimeout          errors.ErrorType = "timeout"
	ErrorTypeContent          errors.ErrorType = "content"
	ErrorTypeStatusCode       errors.ErrorType = "status_code"
	ErrorTypeSsl              errors.ErrorType = "ssl"
	ErrorTypeBadRequest       errors.ErrorType = "bad_request"
)
