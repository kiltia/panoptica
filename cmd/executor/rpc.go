package main

import (
	"context"
	"fmt"

	executorapi "crawler/gen/protos/executor"
	scraperapi "crawler/gen/protos/scraper"

	"crawler/internal/executor"
	conv "crawler/pkg/converters"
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

func (s *GrpcService) Scrape(
	ctx context.Context,
	rpcRequest *connect.Request[executorapi.ExecutorRequest],
) (*connect.Response[scraperapi.ScrapeResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new single URL request")

	request, err := ConvertScrapeHandlerRequestFromProto(rpcRequest.Msg)
	if err != nil {
		return nil, fmt.Errorf("converting Scrape request from proto: %w", err)
	}
	request.Header = rpcRequest.Header()
	requestCopy := request.ScrapeRequest

	resp, err := s.service.GetSingleRequest(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("perfoming single request: %w", err)
	}
	resp.Request = requestCopy

	out := conv.ConvertRespToProto(resp, rpcRequest.Msg.Request)

	return &connect.Response[scraperapi.ScrapeResponse]{
		Msg: out,
	}, nil
}

func (s *GrpcService) ScrapeRecursive(
	ctx context.Context,
	rpcRequest *connect.Request[executorapi.RecursiveExecutorRequest],
) (*connect.Response[executorapi.RecursiveExecutorResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new Web Verifier request")

	request, err := conv.ConvertRecursiveRequestFromProto(rpcRequest.Msg)
	if err != nil {
		return nil, fmt.Errorf(
			"converting recursive request from proto: %w",
			err,
		)
	}
	request.Header = rpcRequest.Header()

	resp, err := s.service.GetRecursiveRequest(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("perfoming recursive request: %w", err)
	}

	out := ConvertRecursiveResponseToProto(resp, rpcRequest.Msg.Request)
	return &connect.Response[executorapi.RecursiveExecutorResponse]{
		Msg: out,
	}, nil
}

func (s *GrpcService) ScrapeLLM(
	ctx context.Context,
	rpcRequest *connect.Request[executorapi.LLMRequest],
) (*connect.Response[executorapi.LLMResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new LLM request")

	request, err := ConvertLLMRequestFromProto(rpcRequest.Msg)
	if err != nil {
		return nil, fmt.Errorf("converting LLM request from proto: %w", err)
	}
	request.Header = rpcRequest.Header()

	resp, err := s.service.PostLLMRequest(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("perfoming LLM request: %w", err)
	}

	out := ConvertLLMResponseToProto(*resp, rpcRequest.Msg.Request)
	return &connect.Response[executorapi.LLMResponse]{
		Msg: out,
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
		BaseMapReduceRequest: pkgexecutor.BaseMapReduceRequest{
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
		if ce, ok := r.Error.(*errors.CrawlerError); ok {
			response.Error = conv.ConvertCrawlerErrorToProto(ce)
		} else {
			response.Error = &scraperapi.CrawlerError{
				Reason: r.Error.Error(),
			}
		}
	}

	if len(r.DebugInfo) > 0 {
		response.DebugInfo = &anypb.Any{}
	}

	return response
}

// ConvertLLMResponseToProto converts service ExecutorResponse to proto LLMResponse
func ConvertLLMResponseToProto(
	r pkgexecutor.ExecutorResponse,
	request *scraperapi.ScrapeRequest,
) *executorapi.LLMResponse {
	response := &executorapi.LLMResponse{}

	// Convert responses
	for _, resp := range r.Responses {
		protoResp := conv.ConvertRespToProto(&resp, request)
		response.Responses = append(response.Responses, protoResp)
	}

	if ce, ok := r.Error.(*errors.CrawlerError); ok {
		response.Error = conv.ConvertCrawlerErrorToProto(ce)
	} else {
		response.Error = &scraperapi.CrawlerError{
			Reason: r.Error.Error(),
		}
	}

	// Convert debug info if present - for now leave as nil since structure is unstable
	if len(r.DebugInfo) > 0 {
		response.DebugInfo = &anypb.Any{}
	}

	return response
}

func (s *GrpcService) Parse(
	ctx context.Context,
	rpcRequest *connect.Request[executorapi.ParseExecutorRequest],
) (*connect.Response[scraperapi.ScrapeResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new Parse request")

	request, err := ConvertParseHandlerRequestFromProto(rpcRequest.Msg)
	if err != nil {
		return nil, fmt.Errorf("converting Parse request from proto: %w", err)
	}
	request.Header = rpcRequest.Header()

	requestCopy := request.ScrapeRequest

	if rpcRequest.Msg.HeadlessMode == 0 {
		if rpcRequest.Msg.HeadlessBrowser == 0 {
			request.HeadlessMode = scraper.ModeSimple
		} else {
			request.HeadlessMode = scraper.HeadlessMode(rpcRequest.Msg.HeadlessBrowser)
		}
	}

	result, err := s.service.GetSingleRequest(ctx, request)
	if err != nil {
		return nil, err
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

	out := conv.ConvertRespToProto(result, req)

	return &connect.Response[scraperapi.ScrapeResponse]{
		Msg: out,
	}, nil
}
