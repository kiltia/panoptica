package main

import (
	"context"

	executorapi "crawler/gen/protos/executor"
	scraperapi "crawler/gen/protos/scraper"

	"crawler/internal/executor"
	conv "crawler/internal/scraper"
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

func (s *GrpcService) ScrapeWV(
	ctx context.Context,
	r *connect.Request[executorapi.WebVerifierRequest],
) (*connect.Response[executorapi.MapReduceResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new Web Verifier request")

	in := ConvertToWebVerifierRequest(r.Msg)

	if r.Msg.Request.HeadlessMode == 0 {
		if r.Msg.Request.HeadlessBrowser == 0 {
			in.Mode = scraper.ModeSimple
		} else {
			in.Mode = scraper.HeadlessMode(r.Msg.Request.HeadlessBrowser)
		}
	}

	result, err := s.service.GetWebVerificationRequest(ctx, in)
	if err != nil {
		return nil, err
	}

	out := ConvertToMapReduceProtoResponse(result)
	return &connect.Response[executorapi.MapReduceResponse]{
		Msg: out,
	}, nil
}

func (s *GrpcService) ScrapeLLM(
	ctx context.Context,
	r *connect.Request[executorapi.LLMRequest],
) (*connect.Response[executorapi.LLMResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new LLM request")

	in := ConvertToLLMExecutorRequest(r.Msg)

	if r.Msg.Request.HeadlessMode == 0 {
		if r.Msg.Request.HeadlessBrowser == 0 {
			in.Mode = scraper.ModeSimple
		} else {
			in.Mode = scraper.HeadlessMode(r.Msg.Request.HeadlessBrowser)
		}
	}

	result, err := s.service.PostLLMRequest(ctx, in)
	if err != nil {
		return nil, err
	}

	out := ConvertToLLMProtoResponse(*result)
	return &connect.Response[executorapi.LLMResponse]{
		Msg: out,
	}, nil
}

func (s *GrpcService) Scrape(
	ctx context.Context,
	r *connect.Request[executorapi.ExecutorRequest],
) (*connect.Response[scraperapi.ScrapeResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new single URL request")

	in := ConvertToExecutorRequest(r.Msg)

	requestCopy := in.ScrapeRequest

	if r.Msg.Request.HeadlessMode == 0 {
		if r.Msg.Request.HeadlessBrowser == 0 {
			in.Mode = scraper.ModeSimple
		} else {
			in.Mode = scraper.HeadlessMode(r.Msg.Request.HeadlessBrowser)
		}
	}

	result, err := s.service.GetSingleRequest(ctx, in)
	if err != nil {
		return nil, err
	}
	result.Request = requestCopy

	out := conv.ConvertScrapeResponseToProto(result, r.Msg.Request)

	return &connect.Response[scraperapi.ScrapeResponse]{
		Msg: out,
	}, nil
}

func (s *GrpcService) Parse(
	ctx context.Context,
	r *connect.Request[executorapi.ParseExecutorRequest],
) (*connect.Response[scraperapi.ScrapeResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new Parse request")

	in := ConvertParseExecutorRequest(r.Msg)

	requestCopy := in.ScrapeRequest

	if r.Msg.HeadlessMode == 0 {
		if r.Msg.HeadlessBrowser == 0 {
			in.Mode = scraper.ModeSimple
		} else {
			in.Mode = scraper.HeadlessMode(r.Msg.HeadlessBrowser)
		}
	}

	result, err := s.service.GetSingleRequest(ctx, &in.ExecutorRequest)
	if err != nil {
		return nil, err
	}
	result.Request = requestCopy

	// Convert ParseExecutorRequest to a ScrapeRequest for proto conversion
	req := &scraperapi.ScrapeRequest{
		Url:             r.Msg.Url,
		HeadlessBrowser: r.Msg.HeadlessBrowser,
		SkipRobotsCheck: r.Msg.SkipRobotsCheck,
		ForceRefresh:    r.Msg.ForceRefresh,
		ParseMarkdown:   r.Msg.ParseMarkdown,
		ParseEmails:     r.Msg.ParseEmails,
		DebugSleep:      r.Msg.DebugSleep,
		ApiKey:          r.Msg.ApiKey,
		Field:           r.Msg.Field,
		Service:         r.Msg.Service,
		HeadlessMode:    r.Msg.HeadlessMode,
	}

	out := conv.ConvertScrapeResponseToProto(result, req)

	return &connect.Response[scraperapi.ScrapeResponse]{
		Msg: out,
	}, nil
}

// Specific request converters

// ConvertToWebVerifierRequest converts proto WebVerifierRequest to service WebVerifierRequest
func ConvertToWebVerifierRequest(
	in *executorapi.WebVerifierRequest,
) *pkgexecutor.WebVerifierRequest {
	return &pkgexecutor.BaseMapReduceRequest{
		ExecutorRequest: pkgexecutor.ExecutorRequest{
			ScrapeRequest:    conv.ConvertScrapeRequestFromProto(in.Request),
			EnableCrawlDelay: in.EnableCrawlDelay,
			EnableDomainLock: in.EnableDomainLock,
			Polite:           in.Polite,
			Debug:            in.Debug,
		},
		MaxUsefulUrls: int(in.MaxUsefulUrls),
		Depth:         int(in.Depth),
		StableURLs:    in.StableUrls,
	}
}

// ConvertToLLMExecutorRequest converts proto LLMRequest to service LLMExecutorRequest
func ConvertToLLMExecutorRequest(
	in *executorapi.LLMRequest,
) *pkgexecutor.LLMExecutorRequest {
	req := &pkgexecutor.LLMExecutorRequest{
		BaseMapReduceRequest: pkgexecutor.BaseMapReduceRequest{
			ExecutorRequest: pkgexecutor.ExecutorRequest{
				ScrapeRequest: conv.ConvertScrapeRequestFromProto(
					in.Request,
				),
				EnableCrawlDelay: in.EnableCrawlDelay,
				EnableDomainLock: in.EnableDomainLock,
				Polite:           in.Polite,
				Debug:            in.Debug,
			},
			MaxUsefulUrls: int(in.MaxUsefulUrls),
			Depth:         int(in.Depth),
			StableURLs:    in.StableUrls,
		},
	}

	if in.Options != nil {
		req.LLMExecutionOptions = pkgexecutor.LLMExecutionOptions{
			URLSelectionOptions: pkgexecutor.TaskOptions{
				Prompt: in.Options.UrlSelection.Prompt,
				Config: func() []byte {
					if in.Options.UrlSelection.Options != nil {
						return in.Options.UrlSelection.Options.Value
					}
					return nil
				}(),
			},
			PageProcessingOptions: pkgexecutor.TaskOptions{
				Prompt: in.Options.PageProcessing.Prompt,
				Config: func() []byte {
					if in.Options.PageProcessing.Options != nil {
						return in.Options.PageProcessing.Options.Value
					}
					return nil
				}(),
			},
			ResultProcessingOptions: pkgexecutor.TaskOptions{
				Prompt: in.Options.ResultProcessing.Prompt,
				Config: func() []byte {
					if in.Options.ResultProcessing.Options != nil {
						return in.Options.ResultProcessing.Options.Value
					}
					return nil
				}(),
			},
			Model: in.Options.Model,
			GroupingStrategy: func() pkgexecutor.GroupingStrategy {
				switch in.Options.GroupingStrategy {
				case executorapi.GroupingStrategy_GROUP_BY_PAGE:
					return pkgexecutor.GroupingStrategyPage
				case executorapi.GroupingStrategy_GROUP_BY_LENGTH:
					return pkgexecutor.GroupingStrategyChunk
				default:
					return pkgexecutor.GroupingStrategyPage
				}
			}(),
			ChunkSize: func() int {
				if in.Options.ChunkSize != nil {
					return int(*in.Options.ChunkSize)
				}
				return 0
			}(),
		}
	}

	return req
}

func ConvertParseExecutorRequest(
	in *executorapi.ParseExecutorRequest,
) *pkgexecutor.BaseMapReduceRequest {
	// Create a ScrapeRequest from ParseExecutorRequest fields
	scrapeRequest := &scraperapi.ScrapeRequest{
		Url:             in.Url,
		HeadlessBrowser: in.HeadlessBrowser,
		SkipRobotsCheck: in.SkipRobotsCheck,
		ForceRefresh:    in.ForceRefresh,
		ParseMarkdown:   in.ParseMarkdown,
		ParseEmails:     in.ParseEmails,
		DebugSleep:      in.DebugSleep,
		ApiKey:          in.ApiKey,
		Field:           in.Field,
		Service:         in.Service,
		HeadlessMode:    in.HeadlessMode,
	}

	return &pkgexecutor.BaseMapReduceRequest{
		ExecutorRequest: pkgexecutor.ExecutorRequest{
			ScrapeRequest:    conv.ConvertScrapeRequestFromProto(scrapeRequest),
			EnableCrawlDelay: in.EnableCrawlDelay,
			EnableDomainLock: in.EnableDomainLock,
			Polite:           in.Polite,
			Debug:            in.Debug,
		},
		MaxUsefulUrls: 0, // ParseExecutorRequest doesn't have these fields
		Depth:         0,
		StableURLs:    false,
	}
}

// ConvertToExecutorRequest converts proto ExecutorRequest to service ExecutorRequest
func ConvertToExecutorRequest(
	in *executorapi.ExecutorRequest,
) *pkgexecutor.ExecutorRequest {
	return &pkgexecutor.ExecutorRequest{
		ScrapeRequest:    conv.ConvertScrapeRequestFromProto(in.Request),
		EnableCrawlDelay: in.EnableCrawlDelay,
		EnableDomainLock: in.EnableDomainLock,
		Polite:           in.Polite,
		Debug:            in.Debug,
	}
}

// Response converters

// ConvertToMapReduceProtoResponse converts service ExecutorResponse to proto MapReduceResponse
func ConvertToMapReduceProtoResponse(
	in *pkgexecutor.ExecutorResponse,
) *executorapi.MapReduceResponse {
	response := &executorapi.MapReduceResponse{}

	// Convert responses
	for _, resp := range in.Responses {
		protoResp := conv.ConvertScrapeResponseToProto(&resp, nil)
		response.Responses = append(response.Responses, protoResp)
	}

	// Convert error if present
	response.Error = ConvertExecutorErrorToProto(in.Error)

	// Convert debug info if present - for now leave as nil since structure is unstable
	if len(in.DebugInfo) > 0 {
		response.DebugInfo = &anypb.Any{}
	}

	return response
}

// ConvertToLLMProtoResponse converts service ExecutorResponse to proto LLMResponse
func ConvertToLLMProtoResponse(
	in pkgexecutor.ExecutorResponse,
) *executorapi.LLMResponse {
	response := &executorapi.LLMResponse{}

	// Convert responses
	for _, resp := range in.Responses {
		protoResp := conv.ConvertScrapeResponseToProto(&resp, nil)
		response.Responses = append(response.Responses, protoResp)
	}

	// Convert error if present
	response.Error = ConvertExecutorErrorToProto(in.Error)

	// Convert debug info if present - for now leave as nil since structure is unstable
	if len(in.DebugInfo) > 0 {
		response.DebugInfo = &anypb.Any{}
	}

	return response
}

// ConvertExecutorErrorToProto converts executor error to proto CrawlerError
func ConvertExecutorErrorToProto(in error) *scraperapi.CrawlerError {
	if in == nil {
		return nil
	}
	return &scraperapi.CrawlerError{
		Reason: in.Error(),
	}
}
