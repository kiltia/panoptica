package main

import (
	"context"

	executorapi "crawler/gen/protos/executor"
	scraperapi "crawler/gen/protos/scraper"

	"crawler/internal/executor"
	conv "crawler/internal/scraper"
	"crawler/pkg/errors"
	pkgexecutor "crawler/pkg/executor"
	"crawler/pkg/scraper"

	"connectrpc.com/connect"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"google.golang.org/protobuf/types/known/anypb"
)

type GrpcService struct {
	service *executor.ExecutorService
}

func NewGrpcService(svc *executor.ExecutorService) *GrpcService {
	return &GrpcService{
		service: svc,
	}
}

func (s *GrpcService) ScrapeRecursive(
	ctx context.Context,
	rpcRequest *connect.Request[executorapi.RecursiveExecutorRequest],
) (*connect.Response[executorapi.RecursiveExecutorResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new Web Verifier request")

	request := ConvertRecursiveRequest(rpcRequest.Msg)
	request.Header = rpcRequest.Header()

	if rpcRequest.Msg.Request.HeadlessMode == 0 {
		if rpcRequest.Msg.Request.HeadlessBrowser == 0 {
			request.Mode = scraper.ModeSimple
		} else {
			request.Mode = scraper.HeadlessMode(rpcRequest.Msg.Request.HeadlessBrowser)
		}
	}

	result, err := s.service.GetRecursiveRequest(ctx, request)
	if err != nil {
		return nil, err
	}

	out := ConvertRecursiveResponse(result, rpcRequest.Msg.Request)
	return &connect.Response[executorapi.RecursiveExecutorResponse]{
		Msg: out,
	}, nil
}

func (s *GrpcService) ScrapeLLM(
	ctx context.Context,
	rpcRequest *connect.Request[executorapi.LLMRequest],
) (*connect.Response[executorapi.LLMResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new LLM request")

	request := ConvertLLMRequest(rpcRequest.Msg)
	request.Header = rpcRequest.Header()

	if rpcRequest.Msg.Request.HeadlessMode == 0 {
		if rpcRequest.Msg.Request.HeadlessBrowser == 0 {
			request.Mode = scraper.ModeSimple
		} else {
			request.Mode = scraper.HeadlessMode(rpcRequest.Msg.Request.HeadlessBrowser)
		}
	}

	result, err := s.service.PostLLMRequest(ctx, request)
	if err != nil {
		return nil, err
	}

	out := ConvertLLMResponse(*result, rpcRequest.Msg.Request)
	return &connect.Response[executorapi.LLMResponse]{
		Msg: out,
	}, nil
}

func (s *GrpcService) Scrape(
	ctx context.Context,
	rpcRequest *connect.Request[executorapi.ExecutorRequest],
) (*connect.Response[scraperapi.ScrapeResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new single URL request")

	request := ConvertScrapeRequest(rpcRequest.Msg)
	request.Header = rpcRequest.Header()

	requestCopy := request.ScrapeRequest

	if rpcRequest.Msg.Request.HeadlessMode == 0 {
		if rpcRequest.Msg.Request.HeadlessBrowser == 0 {
			request.Mode = scraper.ModeSimple
		} else {
			request.Mode = scraper.HeadlessMode(rpcRequest.Msg.Request.HeadlessBrowser)
		}
	}

	result, err := s.service.GetSingleRequest(ctx, request)
	if err != nil {
		return &connect.Response[scraperapi.ScrapeResponse]{
			Msg: &scraperapi.ScrapeResponse{
				Error: ConvertExecutorErrorToProto(err),
			},
		}, nil
	}
	result.Request = requestCopy

	out := conv.ConvertScrapeResponse(result, rpcRequest.Msg.Request)

	return &connect.Response[scraperapi.ScrapeResponse]{
		Msg: out,
	}, nil
}

func (s *GrpcService) Parse(
	ctx context.Context,
	rpcRequest *connect.Request[executorapi.ParseExecutorRequest],
) (*connect.Response[scraperapi.ScrapeResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new Parse request")

	request := ConvertParseRequest(rpcRequest.Msg)
	request.Header = rpcRequest.Header()

	requestCopy := request.ScrapeRequest

	if rpcRequest.Msg.HeadlessMode == 0 {
		if rpcRequest.Msg.HeadlessBrowser == 0 {
			request.Mode = scraper.ModeSimple
		} else {
			request.Mode = scraper.HeadlessMode(rpcRequest.Msg.HeadlessBrowser)
		}
	}

	result, err := s.service.GetSingleRequest(ctx, request)
	if err != nil {
		return &connect.Response[scraperapi.ScrapeResponse]{
			Msg: &scraperapi.ScrapeResponse{
				Error: ConvertExecutorErrorToProto(err),
			},
		}, nil
	}
	result.Request = requestCopy

	// Convert ParseExecutorRequest to a ScrapeRequest for proto conversion
	req := &scraperapi.ScrapeRequest{
		Url:             rpcRequest.Msg.Url,
		HeadlessBrowser: rpcRequest.Msg.HeadlessBrowser,
		SkipRobotsCheck: rpcRequest.Msg.SkipRobotsCheck,
		ForceRefresh:    rpcRequest.Msg.ForceRefresh,
		ParseMarkdown:   rpcRequest.Msg.ParseMarkdown,
		ParseEmails:     rpcRequest.Msg.ParseEmails,
		DebugSleep:      rpcRequest.Msg.DebugSleep,
		Field:           rpcRequest.Msg.Field,
		Service:         rpcRequest.Msg.Service,
		HeadlessMode:    rpcRequest.Msg.HeadlessMode,
	}

	out := conv.ConvertScrapeResponse(result, req)

	return &connect.Response[scraperapi.ScrapeResponse]{
		Msg: out,
	}, nil
}

func ConvertRecursiveRequest(
	r *executorapi.RecursiveExecutorRequest,
) *pkgexecutor.BaseMapReduceRequest {
	return &pkgexecutor.BaseMapReduceRequest{
		ExecutorRequest: pkgexecutor.ExecutorRequest{
			ScrapeRequest:    conv.ConvertScrapeRequest(r.Request),
			EnableCrawlDelay: r.EnableCrawlDelay,
			EnableDomainLock: r.EnableDomainLock,
			Polite:           r.Polite,
			Debug:            r.Debug,
		},
		MaxUsefulUrls: int(r.MaxUsefulUrls),
		Depth:         int(r.Depth),
		StableURLs:    r.StableUrls,
	}
}

func ConvertLLMRequest(
	r *executorapi.LLMRequest,
) *pkgexecutor.LLMExecutorRequest {
	req := &pkgexecutor.LLMExecutorRequest{
		BaseMapReduceRequest: pkgexecutor.BaseMapReduceRequest{
			ExecutorRequest: pkgexecutor.ExecutorRequest{
				ScrapeRequest: conv.ConvertScrapeRequest(
					r.Request,
				),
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

	if r.Options != nil {
		req.LLMExecutionOptions = pkgexecutor.LLMExecutionOptions{
			URLSelectionOptions: pkgexecutor.TaskOptions{
				Prompt: r.Options.UrlSelection.Prompt,
				Config: func() []byte {
					if r.Options.UrlSelection.Options != nil {
						return r.Options.UrlSelection.Options.Value
					}
					return nil
				}(),
			},
			PageProcessingOptions: pkgexecutor.TaskOptions{
				Prompt: r.Options.PageProcessing.Prompt,
				Config: func() []byte {
					if r.Options.PageProcessing.Options != nil {
						return r.Options.PageProcessing.Options.Value
					}
					return nil
				}(),
			},
			ResultProcessingOptions: pkgexecutor.TaskOptions{
				Prompt: r.Options.ResultProcessing.Prompt,
				Config: func() []byte {
					if r.Options.ResultProcessing.Options != nil {
						return r.Options.ResultProcessing.Options.Value
					}
					return nil
				}(),
			},
			Model: r.Options.Model,
			GroupingStrategy: func() pkgexecutor.GroupingStrategy {
				switch r.Options.GroupingStrategy {
				case executorapi.GroupingStrategy_GROUP_BY_PAGE:
					return pkgexecutor.GroupingStrategyPage
				case executorapi.GroupingStrategy_GROUP_BY_LENGTH:
					return pkgexecutor.GroupingStrategyChunk
				default:
					return pkgexecutor.GroupingStrategyPage
				}
			}(),
			ChunkSize: func() int {
				if r.Options.ChunkSize != nil {
					return int(*r.Options.ChunkSize)
				}
				return 0
			}(),
		}
	}

	return req
}

func ConvertParseRequest(
	r *executorapi.ParseExecutorRequest,
) *pkgexecutor.ExecutorRequest {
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

	return &pkgexecutor.ExecutorRequest{
		ScrapeRequest:    conv.ConvertScrapeRequest(scrapeRequest),
		EnableCrawlDelay: r.EnableCrawlDelay,
		EnableDomainLock: r.EnableDomainLock,
		Polite:           r.Polite,
		Debug:            r.Debug,
	}
}

// ConvertScrapeRequest converts proto ExecutorRequest to service ExecutorRequest
func ConvertScrapeRequest(
	r *executorapi.ExecutorRequest,
) *pkgexecutor.ExecutorRequest {
	return &pkgexecutor.ExecutorRequest{
		ScrapeRequest:    conv.ConvertScrapeRequest(r.Request),
		EnableCrawlDelay: r.EnableCrawlDelay,
		EnableDomainLock: r.EnableDomainLock,
		Polite:           r.Polite,
		Debug:            r.Debug,
	}
}

func ConvertRecursiveResponse(
	r *pkgexecutor.ExecutorResponse,
	request *scraperapi.ScrapeRequest,
) *executorapi.RecursiveExecutorResponse {
	response := &executorapi.RecursiveExecutorResponse{}

	for _, resp := range r.Responses {
		protoResp := conv.ConvertScrapeResponse(&resp, request)
		response.Responses = append(response.Responses, protoResp)
	}

	response.Error = ConvertExecutorErrorToProto(r.Error)

	if len(r.DebugInfo) > 0 {
		response.DebugInfo = &anypb.Any{}
	}

	return response
}

// ConvertLLMResponse converts service ExecutorResponse to proto LLMResponse
func ConvertLLMResponse(
	r pkgexecutor.ExecutorResponse,
	request *scraperapi.ScrapeRequest,
) *executorapi.LLMResponse {
	response := &executorapi.LLMResponse{}

	// Convert responses
	for _, resp := range r.Responses {
		protoResp := conv.ConvertScrapeResponse(&resp, request)
		response.Responses = append(response.Responses, protoResp)
	}

	// Convert error if present
	response.Error = ConvertExecutorErrorToProto(r.Error)

	// Convert debug info if present - for now leave as nil since structure is unstable
	if len(r.DebugInfo) > 0 {
		response.DebugInfo = &anypb.Any{}
	}

	return response
}

// ConvertExecutorErrorToProto converts executor error to proto CrawlerError
func ConvertExecutorErrorToProto(err error) *scraperapi.CrawlerError {
	if err == nil {
		return nil
	}
	if conv, ok := err.(*errors.CrawlerError); ok {
		return &scraperapi.CrawlerError{
			Reason:         conv.Reason,
			Type:           string(conv.Type),
			Code:           string(conv.Code),
			ErrorRepr:      conv.ErrorRepr,
			HeadlessNeeded: conv.HeadlessNeeded,
			Retryable:      conv.Retryable,
		}
	}
	return &scraperapi.CrawlerError{
		Reason: err.Error(),
	}
}
