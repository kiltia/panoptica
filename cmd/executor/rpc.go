package main

import (
	"context"
	"fmt"

	executorapi "crawler/gen/protos/executor"
	scraperapi "crawler/gen/protos/scraper"

	"crawler/internal/executor"
	conv "crawler/pkg/converters"
	"crawler/pkg/scraper"

	"connectrpc.com/connect"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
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

	out, err := ConvertLLMResponseToProto(*resp, rpcRequest.Msg.Request)
	if err != nil {
		return nil, fmt.Errorf("converting LLM response to proto: %w", err)
	}
	return &connect.Response[executorapi.LLMResponse]{
		Msg: out,
	}, nil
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
		return nil, fmt.Errorf("perfoming single request: %w", err)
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
