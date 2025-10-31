package executor

type LLMExecutionOptions struct {
	URLSelection     TaskOptions      `json:"url_selection"     `
	PageProcessing   TaskOptions      `json:"page_processing"   `
	ResultProcessing TaskOptions      `json:"result_processing" `
	Model            string           `json:"model"                     `
	GroupingStrategy GroupingStrategy `json:"grouping_strategy"         `
	ChunkSize        int              `json:"chunk_size"                `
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
