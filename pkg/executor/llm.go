package executor

type LLMExecutionOptions struct {
	URLSelectionOptions     TaskOptions      `json:"url_selection_options"     validate:"omitempty"                 description:"These options control URL selection behavior"`
	PageProcessingOptions   TaskOptions      `json:"page_processing_options"   validate:"omitempty"                 description:"These options control how single page is processed"`
	ResultProcessingOptions TaskOptions      `json:"result_processing_options" validate:"omitempty"                 description:"These options control how results of page processing are aggregated in a final result"`
	Model                   string           `json:"model"                     validate:"required"                  description:"Model to use for LLM processing"`
	GroupingStrategy        GroupingStrategy `json:"grouping_strategy"         validate:"required,oneof=page chunk" description:"Whether to group text by page or by chunks of certain length"                          enums:"page,chunk" default:"chunk"`
	ChunkSize               int              `json:"chunk_size"`
}

type LLMExecutorRequest struct {
	BaseMapReduceRequest
	/* LLM Mode */
	// These options controls LLM mode behaviour
	LLMExecutionOptions
}
