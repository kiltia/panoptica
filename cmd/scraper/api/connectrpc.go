// Package handlers provides handler function for the Scraper service.
package api

import (
	"context"
	"fmt"

	scraperv1 "crawler/gen/protos/scraper/v1"
	"crawler/pkg/scraper"

	"connectrpc.com/connect"
	"github.com/jinzhu/copier"
)

type ScraperServer struct{}

func (s *ScraperServer) Parse(
	ctx context.Context,
	r *connect.Request[scraperv1.ScrapeRequest],
) (*connect.Response[scraperv1.ScrapeResponse], error) {
	var in scraper.ScrapeRequest
	if err := copier.Copy(&in, r.Msg); err != nil {
		return nil, fmt.Errorf("copying request: %w", err)
	}

	requestCopy := in

	if r.Msg.Mode == nil {
		if r.Msg.HeadlessBrowser == nil {
			in.Mode = scraper.Unspecified
		} else {
			in.Mode = scraper.ScrapingMode(*r.Msg.HeadlessBrowser)
		}
	}

	result, err := ScrapePage(ctx, &in)
	if err != nil {
		return nil, err
	}

	result.Request = requestCopy

	var resp scraperv1.ScrapeResponse
	if err := copier.Copy(&resp, result); err != nil {
		return nil, fmt.Errorf("copying response: %w", err)
	} else {
		return &connect.Response[scraperv1.ScrapeResponse]{
			Msg: &resp,
		}, nil
	}
}
