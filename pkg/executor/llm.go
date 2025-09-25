package executor

type LLMExecutionOptions struct {
	URLSelectionOptions     TaskOptions      `json:"url_selection_options"     copier:"must,nopanic"`
	PageProcessingOptions   TaskOptions      `json:"page_processing_options"   copier:"must,nopanic"`
	ResultProcessingOptions TaskOptions      `json:"result_processing_options" copier:"must,nopanic"`
	Model                   string           `json:"model"                     copier:"must,nopanic"`
	GroupingStrategy        GroupingStrategy `json:"grouping_strategy"         copier:"must,nopanic"`
	ChunkSize               int              `json:"chunk_size"                copier:"must,nopanic"`
}

type LLMExecutorRequest struct {
	BaseMapReduceRequest
	/* LLM Mode */
	// These options controls LLM mode behaviour
	LLMExecutionOptions
}
