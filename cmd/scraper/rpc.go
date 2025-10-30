package main

import (
	"context"
	"fmt"

	scraperv1 "crawler/gen/protos/scraper"
	"crawler/internal/scraper"
	"crawler/pkg/converters"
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
	in, err := converters.ConvertReqFromProto(r.Msg)
	if err != nil {
		return nil, fmt.Errorf("converting request from proto: %w", err)
	}

	requestCopy := in

	if r.Msg.HeadlessMode == 0 {
		if r.Msg.HeadlessBrowser == 0 {
			in.HeadlessMode = pkgscraper.ModeSimple
		} else {
			in.HeadlessMode = pkgscraper.HeadlessMode(r.Msg.HeadlessBrowser)
		}
	}

	result, err := s.ScraperService.ScrapePage(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("scraping page: %w", err)
	}

	result.Request = *requestCopy

	return &connect.Response[scraperv1.ScrapeResponse]{
		Msg: converters.ConvertRespToProto(result, r.Msg),
	}, nil
}
