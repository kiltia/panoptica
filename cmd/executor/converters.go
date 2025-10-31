package main

import (
	"fmt"

	executorapi "crawler/gen/protos/executor"
	scraperapi "crawler/gen/protos/scraper"

	conv "crawler/pkg/converters"
	"crawler/pkg/errors"
	pkgexecutor "crawler/pkg/executor"

	"google.golang.org/protobuf/types/known/anypb"
)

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
