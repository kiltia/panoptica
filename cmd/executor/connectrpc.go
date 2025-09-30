package main

import (
	"context"
	"fmt"

	executorv1 "crawler/gen/protos/executor/v1"
	scraperv1 "crawler/gen/protos/scraper/v1"

	"crawler/internal/executor"
	pkgexecutor "crawler/pkg/executor"
	"crawler/pkg/scraper"

	"connectrpc.com/connect"
	"github.com/jinzhu/copier"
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

func (s *GrpcService) ScrapeWV(
	ctx context.Context,
	r *connect.Request[executorv1.WebVerifierRequest],
) (*connect.Response[executorv1.MapReduceResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new Web Verifier request")
	var in pkgexecutor.WebVerificationRequest

	if err := copier.CopyWithOption(&in, r.Msg, copier.Option{DeepCopy: true}); err != nil {
		return nil, fmt.Errorf("copying request: %w", err)
	}

	if r.Msg.Mode == nil {
		if r.Msg.HeadlessBrowser == nil {
			in.Mode = scraper.Unspecified
		} else {
			in.Mode = scraper.ScrapingMode(*r.Msg.HeadlessBrowser)
		}
	}

	result, err := s.service.GetWebVerificationRequest(ctx, &in)
	if err != nil {
		return nil, err
	}
	var out executorv1.MapReduceResponse
	if err := copier.CopyWithOption(&out, *result, copier.Option{DeepCopy: true, IgnoreEmpty: true}); err != nil {
		return nil, fmt.Errorf("copying response: %w", err)
	}
	return &connect.Response[executorv1.MapReduceResponse]{
		Msg: &out,
	}, nil
}

func (s *GrpcService) ScrapeLLM(
	ctx context.Context,
	r *connect.Request[executorv1.LLMRequest],
) (*connect.Response[executorv1.LLMResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new LLM request")
	var in pkgexecutor.LLMExecutorRequest
	if err := copier.CopyWithOption(&in, r.Msg, copier.Option{DeepCopy: true}); err != nil {
		return nil, fmt.Errorf("copying request: %w", err)
	}

	if r.Msg.Mode == nil {
		if r.Msg.HeadlessBrowser == nil {
			in.Mode = scraper.Unspecified
		} else {
			in.Mode = scraper.ScrapingMode(*r.Msg.HeadlessBrowser)
		}
	}

	result, err := s.service.PostLLMRequest(ctx, &in)
	if err != nil {
		return nil, err
	}
	var out executorv1.LLMResponse
	if err := copier.CopyWithOption(&out, result, copier.Option{DeepCopy: true, IgnoreEmpty: true}); err != nil {
		return nil, fmt.Errorf("copying response: %w", err)
	}
	return &connect.Response[executorv1.LLMResponse]{
		Msg: &out,
	}, nil
}

func (s *GrpcService) Parse(
	ctx context.Context,
	r *connect.Request[executorv1.ExecutorRequest],
) (*connect.Response[scraperv1.ScrapeResponse], error) {
	otelzap.L().Ctx(ctx).Debug("Got new single URL request")
	var in pkgexecutor.ExecutorRequest
	if err := copier.CopyWithOption(&in, r.Msg, copier.Option{DeepCopy: true}); err != nil {
		return nil, connect.NewError(
			connect.CodeInternal,
			fmt.Errorf("copying request: %w", err),
		)
	}

	requestCopy := in.ScrapeRequest

	if r.Msg.Mode == nil {
		if r.Msg.HeadlessBrowser == nil {
			in.Mode = scraper.Unspecified
		} else {
			in.Mode = scraper.ScrapingMode(*r.Msg.HeadlessBrowser)
		}
	}

	result, err := s.service.GetSingleRequest(ctx, &in)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	result.Request = requestCopy

	var out scraperv1.ScrapeResponse
	if err := copier.CopyWithOption(&out, result, copier.Option{DeepCopy: true}); err != nil {
		return nil, connect.NewError(
			connect.CodeInternal,
			fmt.Errorf("copying response: %w", err),
		)
	}

	return &connect.Response[scraperv1.ScrapeResponse]{
		Msg: &out,
	}, nil
}
