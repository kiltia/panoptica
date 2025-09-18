package handlers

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

	copier.Copy(&in, r.Msg)
	in.ExecutionMode = executor.StrategyWV

	result, err := GetWebVerificationRequest(ctx, &in, s.channels)
	if err != nil {
		return nil, err
	}
	var out executorv1.MapReduceResponse
	copier.Copy(&out, result)
	return &connect.Response[executorv1.MapReduceResponse]{
		Msg: &out,
	}, nil
}

func (s *ExecutorServer) ScrapeLLM(
	ctx context.Context,
	r *connect.Request[executorv1.LLMRequest],
) (*connect.Response[executorv1.LLMResponse], error) {
	var in executor.LLMExecutorRequest
	copier.Copy(&in, r.Msg)

	result, err := PostLLMRequest(ctx, &in, s.channels)
	if err != nil {
		return nil, err
	}
	var out executorv1.LLMResponse
	copier.Copy(&out, result)
	return &connect.Response[executorv1.LLMResponse]{
		Msg: &out,
	}, nil
}

func (s *ExecutorServer) Parse(
	ctx context.Context,
	r *connect.Request[executorv1.ExecutorRequest],
) (*connect.Response[scraperv1.ScrapeResponse], error) {
	var in executor.ExecutorRequest
	err := copier.Copy(&in, r.Msg)
	if err != nil {
		return nil, fmt.Errorf("copying request: %w", err)
	}

	if r.Msg.Mode == nil {
		if r.Msg.HeadlessBrowser == nil {
			in.Mode = scraper.SimpleMode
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
	if err = copier.Copy(&out, result); err != nil {
		return nil, fmt.Errorf("copying response: %w", err)
	} else {
		return &connect.Response[scraperv1.ScrapeResponse]{
			Msg: &out,
		}, nil
	}
}
