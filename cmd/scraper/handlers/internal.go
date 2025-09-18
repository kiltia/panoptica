package handlers

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"crawler/internal/scraper/state"
	"crawler/pkg/errors"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"
	"crawler/pkg/urls/urlparse"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func parseData(
	ctx context.Context,
	data scraper.FetcherResult,
	parseMarkdown bool,
	parseEmails bool,
) (parsed scraper.ParserResult, err error) {
	tracer := otel.Tracer("scraper.handlers")
	_, span := tracer.Start(ctx, "parseData",
		trace.WithAttributes(
			attribute.String("url", data.FinalURL),
		),
	)
	defer span.End()

	parsed, err = state.AppState.Scraper.Parse(
		ctx,
		data,
		parseMarkdown,
		parseEmails,
	)
	if err != nil {
		span.RecordError(err)
	}
	return parsed, err
}

var cloudflareRegex = regexp.MustCompile(
	`.*Verifying you are human.*This may take a few seconds.*`,
)

func fetchData(
	ctx context.Context,
	opts scraper.FetchOptions,
) (
	data scraper.FetcherResult,
	triedOptions []string,
	err error,
) {
	parsedURL, err := urlparse.Parse(opts.URL)
	if err != nil {
		return data, triedOptions, err
	}

	urlOptions, err := urls.GetURLOptions(parsedURL)
	if err != nil {
		return data, triedOptions, err
	}
	otelzap.S().Ctx(ctx).Debugw("URL variants", "variants", urlOptions)
	for _, tryURL := range urlOptions {
		triedOptions = append(triedOptions, tryURL.String())
		data, err = state.AppState.Scraper.Fetch(ctx, &tryURL, opts)
		if err == nil {
			break
		}
	}
	return data, triedOptions, err
}

func PerformScraping(
	ctx context.Context,
	in *scraper.ScrapeRequest,
) (*scraper.ScrapeResponse, error) {
	tracer := otel.Tracer("scraper.handlers")
	ctx, span := tracer.Start(ctx, "GetParse",
		trace.WithAttributes(
			attribute.String("url", in.URL),
			attribute.String("headless_strategy", fmt.Sprint(in.Mode)),
		),
	)
	defer span.End()

	var err error

	defer func() {
		if in.DebugSleep != 0 {
			time.Sleep(time.Duration(in.DebugSleep) * time.Second)
		}
	}()

	out := &scraper.ScrapeResponse{}
	out.AddRequestData(in)

	opts := scraper.FetchOptions{
		URL:             in.URL,
		Strat:           in.Mode,
		ForceRefresh:    in.ForceRefresh,
		SkipRobotsCheck: in.SkipRobotsCheck,
	}
	data, triedOptions, err := fetchData(ctx, opts)
	out.AddFetchedData(triedOptions, &data)
	if err != nil && !data.CanBeParsed() {
		otelzap.S().Ctx(ctx).Debugw("Website data parsing failed", "error", err)
		converted, ok := err.(*errors.CrawlerError)
		span.RecordError(err)
		if ok {
			out.Error = converted
			return out, nil
		}
		return out, err
	}

	parsed, err := parseData(
		ctx,
		data,
		in.ParseMarkdown,
		in.ParseEmails,
	)
	if err != nil {
		span.RecordError(err)
		return out, err
	}
	otelzap.Ctx(ctx).Debug("Website data parsing successful")

	out.AddParsedData(&parsed)

	// NOTE(evgenymng): This is hilarious...
	if cloudflareRegex.MatchString(out.HtmlData.FullText) ||
		(strings.Contains(out.HtmlData.Header, "Sorry you have been blocked") && strings.Contains(out.HtmlData.Header, "Cloudflare")) {
		otelzap.Ctx(ctx).Debug("Cloudflare ban detected")
		err := errors.New(
			errors.ErrorTypeContent,
			"Blocked by cloudflare",
			errors.WithErrorCode(errors.ErrorCodeCloudflareBan),
		)
		span.RecordError(err)
		return out, err
	}

	return out, nil
}
