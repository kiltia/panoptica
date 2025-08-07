package handlers

import (
	"io"
	"regexp"
	"strings"
	"sync"
	"time"

	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/state"
	"crawler/pkg/errors"
	"crawler/pkg/models"
	"crawler/pkg/urls"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func GetParse(
	c *gin.Context,
	in *models.ScrapeRequest,
) (*models.ScrapeResponse, error) {
	var err error
	defer func() {
		if in.DebugSleep != 0 {
			time.Sleep(time.Duration(in.DebugSleep) * time.Second)
		}
	}()

	out := &models.ScrapeResponse{}
	defer func() {
		if err == nil {
			c.Set("resp", out)
		}
	}()
	out.AddRequestData(in)

	opts := fetcher.FetchOptions{
		Url:             in.URL,
		Strat:           in.HeadlessStrategy,
		ForceRefresh:    in.ForceRefresh,
		UrlParser:       in.Parser,
		SkipRobotsCheck: in.SkipRobotsCheck,
	}
	data, triedOptions, err := fetchData(c, opts)
	out.AddFetchedData(triedOptions, &data)
	if err != nil && data.StatusCode == 0 {
		return out, err
	}

	parsed, err := parseData(data, in.Parser, in.ParseMarkdown, in.ParseEmails)
	if err != nil {
		return out, err
	}
	zap.S().Debug("Website data parsing successful")

	out.AddParsedData(&parsed)

	// NOTE(evgenymng): This is hilarious...
	if cloudflareRegex.MatchString(out.Parsed.FullText) ||
		(strings.Contains(out.Parsed.Header, "Sorry you have been blocked") && strings.Contains(out.Parsed.Header, "Cloudflare")) {
		zap.S().Debug("Cloudflare ban detected")
		return out, errors.New(
			errors.ErrorTypeContent,
			"Blocked by cloudflare",
			errors.WithErrorCode(errors.ErrorCodeCloudflareBan),
		)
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
	data models.FetcherResult,
	parser models.ContentParserType,
	parseMarkdown bool,
	parseEmails bool,
) (parsed models.ParserResult, err error) {
	parsed, err = state.AppState.Parser.FullParse(
		io.NopCloser(strings.NewReader(data.Content)),
		data.Certificate,
		data.Url,
		parser,
		parseMarkdown,
		parseEmails,
	)
	return parsed, err
}
