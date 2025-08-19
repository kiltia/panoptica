// Package handlers provides handler function for the Scraper service.
package handlers

import (
	"context"
	"regexp"
	"strings"
	"sync"
	"time"

	"crawler/internal/scraper"
	"crawler/internal/scraper/state"
	"crawler/pkg/errors"
	"crawler/pkg/models"
	"crawler/pkg/urls"

	"github.com/gin-gonic/gin"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func GetParse(
	c *gin.Context,
	in *models.ScrapeRequest,
) (*models.ScrapeResponse, error) {
	ctx := c.Request.Context()
	context.AfterFunc(ctx, func() {
		otelzap.Ctx(c).Debug("Request context is done")
	})
	tracer := otel.Tracer("scraper.handlers")
	ctx, span := tracer.Start(ctx, "GetParse",
		trace.WithAttributes(
			attribute.String("url", in.URL),
			attribute.String("headless_strategy", string(in.HeadlessStrategy)),
			attribute.String("parser", string(in.Parser)),
		),
	)
	defer span.End()

	var err error

	defer func() {
		if in.DebugSleep != 0 {
			time.Sleep(time.Duration(in.DebugSleep) * time.Second)
		}
	}()

	out := &models.ScrapeResponse{}
	defer func() {
		c.Set("resp", out)
	}()
	out.AddRequestData(in)

	opts := scraper.FetchOptions{
		Url:             in.URL,
		Strat:           in.HeadlessStrategy,
		ForceRefresh:    in.ForceRefresh,
		UrlParser:       in.Parser,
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
		in.Parser,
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
	if cloudflareRegex.MatchString(out.Parsed.FullText) ||
		(strings.Contains(out.Parsed.Header, "Sorry you have been blocked") && strings.Contains(out.Parsed.Header, "Cloudflare")) {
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

func GetParseV2(
	c *gin.Context,
	in *models.ScrapeRequestV2,
) ([]*models.ScrapeResponse, error) {
	wg := sync.WaitGroup{}

	type Result struct {
		out *models.ScrapeResponse
		err error
	}

	outs := make(chan *Result)
	for _, url := range in.URLs {
		wg.Add(1)
		go func(url urls.RawURL) {
			defer wg.Done()
			out, err := GetParse(c, &models.ScrapeRequest{
				URL: url,
			})
			outs <- &Result{out, err}
		}(url)
	}

	go func() {
		wg.Wait()
		close(outs)
	}()

	var responses []*models.ScrapeResponse
	for r := range outs {
		if r.err != nil {
			return responses, r.err
		}
		responses = append(responses, r.out)
	}

	return responses, nil
}

var cloudflareRegex = regexp.MustCompile(
	`.*Verifying you are human.*This may take a few seconds.*`,
)

func parseData(
	ctx context.Context,
	data models.FetcherResult,
	parser models.ContentParserType,
	parseMarkdown bool,
	parseEmails bool,
) (parsed models.ParserResult, err error) {
	tracer := otel.Tracer("scraper.handlers")
	_, span := tracer.Start(ctx, "parseData",
		trace.WithAttributes(
			attribute.String("parser_type", string(parser)),
			attribute.String("url", data.URL),
		),
	)
	defer span.End()

	parsed, err = state.AppState.Scraper.Parse(
		ctx,
		data,
		parser,
		parseMarkdown,
		parseEmails,
	)
	if err != nil {
		span.RecordError(err)
	}
	return parsed, err
}
