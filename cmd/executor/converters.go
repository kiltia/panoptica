package main

import (
	"fmt"

	executorapi "crawler/gen/protos/executor"
	scraperapi "crawler/gen/protos/scraper"

	conv "crawler/pkg/converters"
	pkgexecutor "crawler/pkg/executor"
)

func ConvertTaskOptionsFromProto(
	r *executorapi.TaskOptions,
) (*pkgexecutor.TaskOptions, error) {
	if r == nil {
		return nil, nil
	}
	config, err := r.Config.MarshalJSON()
	if err != nil {
		return nil, err
	}
	return &pkgexecutor.TaskOptions{
		Prompt: r.Prompt,
		Config: config,
	}, nil
}

func ConvertLLMRequestFromProto(
	r *executorapi.LLMRequest,
) (*pkgexecutor.LLMExecutorRequest, error) {
	req, err := conv.ConvertReqFromProto(r.Request)
	if err != nil {
		return nil, err
	}
	request := &pkgexecutor.LLMExecutorRequest{
		RecursiveRequest: pkgexecutor.RecursiveRequest{
			ExecutorRequest: pkgexecutor.ExecutorRequest{
				ScrapeRequest:    *req,
				EnableCrawlDelay: r.EnableCrawlDelay,
				EnableDomainLock: r.EnableDomainLock,
				Polite:           r.Polite,
				Debug:            r.Debug,
			},
			MaxUsefulUrls: int(r.MaxUsefulUrls),
			Depth:         int(r.Depth),
			StableURLs:    r.StableUrls,
		},
	}

	if r.Options == nil {
		return nil, fmt.Errorf("options are not set")
	}

	urlSelection, err := ConvertTaskOptionsFromProto(r.Options.UrlSelection)
	if err != nil {
		return nil, fmt.Errorf("converting url selection options: %w", err)
	}
	pageProcessing, err := ConvertTaskOptionsFromProto(r.Options.PageProcessing)
	if err != nil {
		return nil, fmt.Errorf("converting page processing options: %w", err)
	}
	resultProcessing, err := ConvertTaskOptionsFromProto(
		r.Options.ResultProcessing,
	)
	if err != nil {
		return nil, fmt.Errorf("converting result processing options: %w", err)
	}

	request.LLMExecutionOptions = pkgexecutor.LLMExecutionOptions{
		URLSelection:     *urlSelection,
		PageProcessing:   *pageProcessing,
		ResultProcessing: *resultProcessing,
		Model:            r.Options.Model,
		GroupingStrategy: func() pkgexecutor.GroupingStrategy {
			switch r.Options.GroupingStrategy {
			case executorapi.GroupingStrategy_GROUP_BY_LENGTH:
				return pkgexecutor.GroupingStrategyChunk
			case executorapi.GroupingStrategy_GROUP_BY_PAGE:
				return pkgexecutor.GroupingStrategyPage
			default:
				panic("unknown grouping strategy")
			}
		}(),
		ChunkSize: func() int {
			if r.Options.ChunkSize == nil {
				return 0
			} else {
				return int(*r.Options.ChunkSize)
			}
		}(),
	}

	return request, nil
}

func ConvertParseHandlerRequestFromProto(
	r *executorapi.ParseExecutorRequest,
) (*pkgexecutor.ExecutorRequest, error) {
	// Create a ScrapeRequest from ParseExecutorRequest fields
	scrapeRequest := &scraperapi.ScrapeRequest{
		Url:             r.Url,
		HeadlessBrowser: r.HeadlessBrowser,
		SkipRobotsCheck: r.SkipRobotsCheck,
		ForceRefresh:    r.ForceRefresh,
		ParseMarkdown:   r.ParseMarkdown,
		ParseEmails:     r.ParseEmails,
		DebugSleep:      r.DebugSleep,
		Field:           r.Field,
		Service:         r.Service,
		HeadlessMode:    r.HeadlessMode,
	}

	req, err := conv.ConvertReqFromProto(scrapeRequest)
	if err != nil {
		return nil, err
	}

	return &pkgexecutor.ExecutorRequest{
		ScrapeRequest:    *req,
		EnableCrawlDelay: r.EnableCrawlDelay,
		EnableDomainLock: r.EnableDomainLock,
		Polite:           r.Polite,
		Debug:            r.Debug,
	}, nil
}

// ConvertScrapeHandlerRequestFromProto converts proto ExecutorRequest to service ExecutorRequest
func ConvertScrapeHandlerRequestFromProto(
	r *executorapi.ExecutorRequest,
) (*pkgexecutor.ExecutorRequest, error) {
	req, err := conv.ConvertReqFromProto(r.Request)
	if err != nil {
		return nil, err
	}
	return &pkgexecutor.ExecutorRequest{
		ScrapeRequest:    *req,
		EnableCrawlDelay: r.EnableCrawlDelay,
		EnableDomainLock: r.EnableDomainLock,
		Polite:           r.Polite,
		Debug:            r.Debug,
	}, nil
}

func ConvertRecursiveResponseToProto(
	r *pkgexecutor.ExecutorResponse,
	request *scraperapi.ScrapeRequest,
) *executorapi.RecursiveExecutorResponse {
	response := &executorapi.RecursiveExecutorResponse{}

	for _, resp := range r.Responses {
		protoResp := conv.ConvertRespToProto(&resp, request)
		response.Responses = append(response.Responses, protoResp)
	}

	if r.Error != nil {
		response.Error = conv.ConvertCrawlerErrorToProto(r.Error)
	}

	// response.DebugInfo.UnmarshalJSON(r.DebugInfo)

	return response
}

// ConvertLLMResponseToProto converts service ExecutorResponse to proto LLMResponse
func ConvertLLMResponseToProto(
	r pkgexecutor.ExecutorResponse,
	request *scraperapi.ScrapeRequest,
) (*executorapi.LLMResponse, error) {
	response := &executorapi.LLMResponse{}

	// Convert responses
	for _, resp := range r.Responses {
		protoResp := conv.ConvertRespToProto(&resp, request)
		response.Responses = append(response.Responses, protoResp)
	}

	if r.Error != nil {
		response.Error = conv.ConvertCrawlerErrorToProto(r.Error)
		return response, nil
	}

	var err error
	response.ExecutionResult, err = conv.ConvExecutionResultToProto(
		r.ExecutionResult,
	)
	if err != nil {
		return nil, fmt.Errorf("converting execution result: %w", err)
	}

	// // Convert debug info if present - for now leave as nil since structure is unstable
	// if len(r.DebugInfo) > 0 {
	// 	response.DebugInfo = &anypb.Any{}
	// }

	return response, nil
}
