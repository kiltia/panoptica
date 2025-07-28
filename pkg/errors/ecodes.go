package errors

const (
	// type: Any
	ErrorCodeNone       ErrorCode = ""
	ErrorCodeUnexpected ErrorCode = "unexpected"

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
	ErrorCodeatus                ErrorCode = "bad_status_code"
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
	ErrorCodeSimpleTimeout        ErrorCode = "simple_timeout"
	ErrorCodeHeadlessTimeout      ErrorCode = "headless_timeout"
	ErrorCodeExecutorTimeout      ErrorCode = "executor_timeout"
	ErrorCodeEventProviderTimeout ErrorCode = "event_provider_timeout"

	// type: SSL
	ErrorCodeCertificateError ErrorCode = "certificate_error"

	// type: Feature
	ErrorCodeHeadlessNotEnabled    ErrorCode = "headless_not_enabled"
	ErrorCodeFeatureNotImplemented ErrorCode = "feature_not_implemented"

	// type: BadRequest
	ErrorCodeInvalidUrl             = "invalid_url"
	ErrorCodeInvalidApiKey          = "invalid_api_key"
	ErrorCodeLogLevelAlreadyChanged = "log_level_already_changed"
	ErrorCodeValidationError        = "validation_error"
)
