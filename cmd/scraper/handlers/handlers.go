// Package handlers provides handler function for the Scraper service.
package handlers

import (
	"context"
	"fmt"

	scraperv1 "crawler/gen/protos/scraper/v1"
	"crawler/pkg/cert"
	"crawler/pkg/errors"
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

	if r.Msg.Mode == nil {
		if r.Msg.HeadlessBrowser == nil {
			in.Mode = scraper.SimpleMode
		} else {
			in.Mode = scraper.ScrapingMode(*r.Msg.HeadlessBrowser)
		}
	}

	result, err := PerformScraping(ctx, &in)
	if err != nil {
		return nil, err
	}

	// NOTE(nrydanov): This is temporary solution to avoid breaking changes.
	// Should be removed after discussions with the team.
	if result.CertificateInfo == nil {
		result.CertificateInfo = &cert.CertificateInfo{}
	}
	if result.Error == nil {
		result.Error = &errors.CrawlerError{}
	}

	result.Request = in

	var resp scraperv1.ScrapeResponse
	if err := copier.Copy(&resp, result); err != nil {
		return nil, fmt.Errorf("copying response: %w", err)
	} else {
		return &connect.Response[scraperv1.ScrapeResponse]{
			Msg: &resp,
		}, nil
	}
}
