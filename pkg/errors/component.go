package errors

func NewComponentError(
	code ErrorCode,
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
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
) *CrawlerError {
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
) *CrawlerError {
	return NewComponentError(
		ErrorCodeEventProviderError,
		reason,
		debugInfo,
		inner...,
	)
}

func NewTaskExecutorError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
	return NewComponentError(
		ErrorCodeTaskExecutorError,
		reason,
		debugInfo,
		inner...,
	)
}

func NewPubsubProviderError(
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *CrawlerError {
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
) *CrawlerError {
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
) *CrawlerError {
	return NewComponentError(
		ErrorCodeLLMError,
		reason,
		debugInfo,
		inner...,
	)
}
