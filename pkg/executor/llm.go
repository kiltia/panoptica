package executor

type LLMExecutionOptions struct {
	URLSelectionOptions     TaskOptions      `json:"url_selection_options"     `
	PageProcessingOptions   TaskOptions      `json:"page_processing_options"   `
	ResultProcessingOptions TaskOptions      `json:"result_processing_options" `
	Model                   string           `json:"model"                     `
	GroupingStrategy        GroupingStrategy `json:"grouping_strategy"         `
	ChunkSize               int              `json:"chunk_size"                `
}

type LLMExecutorRequest struct {
	RecursiveRequest
	/* LLM Mode */
	// These options controls LLM mode behaviour
	LLMExecutionOptions
}

func (r *LLMExecutorRequest) GetRecursiveRequest() *RecursiveRequest {
	return &r.RecursiveRequest
}
