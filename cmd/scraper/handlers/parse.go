package handlers

import (
	"io"
	"regexp"
	"strings"
	"time"

	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/state"
	"crawler/pkg/errors"
	"crawler/pkg/models"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func GetParse(
	c *gin.Context,
	in *models.ScrapeRequest,
) (*models.ScrapeResponse, error) {
	defer func() {
		if in.DebugSleep != 0 {
			time.Sleep(time.Duration(in.DebugSleep) * time.Second)
		}
	}()

	out := &models.ScrapeResponse{}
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

	parsed, err := parseData(data, in.Parser)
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

var cloudflareRegex = regexp.MustCompile(
	`.*Verifying you are human.*This may take a few seconds.*`,
)

func parseData(
	data models.FetcherResult,
	parser models.ContentParserType,
) (parsed models.ParserResult, err error) {
	parsed, err = state.AppState.Parser.FullParse(
		io.NopCloser(strings.NewReader(data.Content)),
		data.Certificate,
		data.Url,
		parser,
	)
	return parsed, err
}
