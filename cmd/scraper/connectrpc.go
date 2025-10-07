package main

import (
	"context"

	scraperv1 "crawler/gen/protos/scraper"
	"crawler/internal/scraper"
	pkgscraper "crawler/pkg/scraper"

	"connectrpc.com/connect"
)

type GrpcService struct {
	ScraperService *scraper.ScraperService
}

func (s *GrpcService) Parse(
	ctx context.Context,
	r *connect.Request[scraperv1.ScrapeRequest],
) (*connect.Response[scraperv1.ScrapeResponse], error) {
	in := ConvertToServiceRequest(r.Msg)

	requestCopy := in

	if r.Msg.HeadlessMode == 0 {
		if r.Msg.HeadlessBrowser == 0 {
			in.Mode = pkgscraper.ModeSimple
		} else {
			in.Mode = pkgscraper.HeadlessMode(r.Msg.HeadlessBrowser)
		}
	}

	result, err := s.ScraperService.ScrapePage(ctx, in)
	if err != nil {
		return nil, err
	}

	result.Request = *requestCopy

	return &connect.Response[scraperv1.ScrapeResponse]{
		Msg: ConvertToProtoResponse(result, r.Msg),
	}, nil
}

// ConvertToServiceRequest converts proto ScrapeRequest to service ScrapeRequest
func ConvertToServiceRequest(
	in *scraperv1.ScrapeRequest,
) *pkgscraper.ScrapeRequest {
	serviceRequest := scraper.ConvertScrapeRequestFromProto(in)
	return &serviceRequest
}

// ConvertToProtoResponse converts service ScrapeResponse to proto ScrapeResponse
func ConvertToProtoResponse(
	in *pkgscraper.ScrapeResponse,
	request *scraperv1.ScrapeRequest,
) *scraperv1.ScrapeResponse {
	return scraper.ConvertScrapeResponseToProto(in, request)
}
