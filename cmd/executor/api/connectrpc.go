package api

import (
	"context"
	"fmt"

	executorv1 "crawler/gen/protos/executor/v1"
	scraperv1 "crawler/gen/protos/scraper/v1"
	ep "crawler/internal/executor/eventprocessing"

	"crawler/pkg/cert"
	"crawler/pkg/errors"
	"crawler/pkg/executor"
	"crawler/pkg/scraper"

	"connectrpc.com/connect"
	"github.com/jinzhu/copier"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

type ExecutorServer struct {
	channels *ep.ChannelState
}

func NewExecutorServer(state *ep.ChannelState) *ExecutorServer {
	return &ExecutorServer{
		channels: state,
	}
}

func (s *ExecutorServer) ScrapeWV(
	ctx context.Context,
	r *connect.Request[executorv1.WebVerifierRequest],
) (*connect.Response[executorv1.MapReduceResponse], error) {
	var in executor.WebVerificationRequest

	if err := copier.CopyWithOption(&in, r.Msg, copier.Option{DeepCopy: true}); err != nil {
		return nil, fmt.Errorf("copying request: %w", err)
	}
	otelzap.S().Debugw("GetWebVerificationRequest", "request", in)

	result, err := GetWebVerificationRequest(ctx, &in, s.channels)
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

func (s *ExecutorServer) ScrapeLLM(
	ctx context.Context,
	r *connect.Request[executorv1.LLMRequest],
) (*connect.Response[executorv1.LLMResponse], error) {
	var in executor.LLMExecutorRequest
	if err := copier.CopyWithOption(&in, r.Msg, copier.Option{DeepCopy: true}); err != nil {
		return nil, fmt.Errorf("copying request: %w", err)
	}

	result, err := PostLLMRequest(ctx, &in, s.channels)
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

func (s *ExecutorServer) Parse(
	ctx context.Context,
	r *connect.Request[executorv1.ExecutorRequest],
) (*connect.Response[scraperv1.ScrapeResponse], error) {
	var in executor.ExecutorRequest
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

	result, err := GetSingleRequest(ctx, &in, s.channels)
	if err != nil {
		return nil, err
	}

	if result.Error == nil {
		result.Error = &errors.CrawlerError{}
	}
	if result.CertificateInfo == nil {
		result.CertificateInfo = &cert.CertificateInfo{}
	}

	var out scraperv1.ScrapeResponse
	if err := copier.CopyWithOption(&out, result, copier.Option{DeepCopy: true, IgnoreEmpty: true}); err != nil {
		return nil, fmt.Errorf("copying response: %w", err)
	}

	return &connect.Response[scraperv1.ScrapeResponse]{
		Msg: &out,
	}, nil
}
