package errors

const (
	ErrorTypeNone             ErrorType = ""
	ErrorTypeUnexpected       ErrorType = "unexpected"
	ErrorTypeFeature          ErrorType = "feature"
	ErrorTypeComponent        ErrorType = "component"
	ErrorTypeNetworkTransport ErrorType = "network/transport"
	ErrorTypeTimeout          ErrorType = "timeout"
	ErrorTypeContent          ErrorType = "content"
	ErrorTypeStatusCode       ErrorType = "status_code"
	ErrorTypeSsl              ErrorType = "ssl"
	ErrorTypeBadRequest       ErrorType = "bad_request"
	ErrorTypeLimit            ErrorType = "limit"
	ErrorTypeValidation       ErrorType = "validation"
)
