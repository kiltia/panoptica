package errors

func NewComponentError(
	code ErrorCode,
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	return New(
		ErrorTypeComponent,
		code,
		reason,
		false,
		false,
		debugInfo,
		inner...,
	)
}

func NewStateProviderError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	return NewComponentError(
		ErrorCodeStateProviderError,
		reason,
		debugInfo,
		inner...,
	)
}

func NewEventProviderError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	return NewComponentError(
		ErrorCodeEventProviderError,
		reason,
		debugInfo,
		inner...,
	)
}

func NewExecutorError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	return NewComponentError(
		ErrorCodeExecutorError,
		reason,
		debugInfo,
		inner...,
	)
}

func NewPubsubProviderError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	return NewComponentError(
		ErrorCodePubsubError,
		reason,
		debugInfo,
		inner...,
	)
}

func NewStorageProviderError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	return NewComponentError(
		ErrorCodeStorageError,
		reason,
		debugInfo,
		inner...,
	)
}

func NewLLMError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *ScraperError {
	return NewComponentError(
		ErrorCodeLLMError,
		reason,
		debugInfo,
		inner...,
	)
}
