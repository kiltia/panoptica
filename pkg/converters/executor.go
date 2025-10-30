package converters

import (
	executorapi "crawler/gen/protos/executor"
	scraperapi "crawler/gen/protos/scraper"

	pkgexecutor "crawler/pkg/executor"
)

func ConvertRecursiveRequestFromProto(
	r *executorapi.RecursiveExecutorRequest,
) (*pkgexecutor.RecursiveExecutorRequest, error) {
	req, err := ConvertReqFromProto(r.Request)
	if err != nil {
		return nil, err
	}
	return &pkgexecutor.BaseMapReduceRequest{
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
	}, nil
}

func ConvertRecursiveResponse(
	r *pkgexecutor.ExecutorResponse,
	request *scraperapi.ScrapeRequest,
) *executorapi.RecursiveExecutorResponse {
	response := &executorapi.RecursiveExecutorResponse{}

	for _, resp := range r.Responses {
		protoResp := ConvertRespToProto(&resp, request)
		response.Responses = append(response.Responses, protoResp)
	}

	// response.Error = ConvertExecutorErrorToProto(r.Error)

	// if len(r.DebugInfo) > 0 {
	// 	response.DebugInfo = &anypb.Any{}
	// }

	return response
}
