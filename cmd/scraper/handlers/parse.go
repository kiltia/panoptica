package handlers

import (
	"io"
	"regexp"
	"strings"
	"time"

	"crawler/internal/scraper/errors"
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/state"
	"crawler/pkg/dto"
	"crawler/pkg/enum"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Parse controller.
//
//	@summary	Fetch and parse website content
//	@tags		crawling
//	@accept		plain
//
//	@produce	json
//
//	@param		request	query		dto.ParseRequest false	"Query params"
//
//	@success	200		{object}	dto.ParseResponse
//
//	@router		/parse [get]
//
//	@security	ApiKeyAuth
func GetParse(c *gin.Context) {
	traceId := c.GetString("trace_id")
	var resp dto.ParseResponse
	var req dto.ParseRequest
	err := req.FromContext(c)
	if err != nil {
		_ = c.Error(err).SetType(gin.ErrorTypeBind)
		return
	}
	zap.S().Debug("Query parameters validation successful")

	defer func() {
		c.Set("resp", resp)
		if req.DebugSleep != 0 {
			time.Sleep(time.Duration(req.DebugSleep) * time.Second)
		}
		if err != nil {
			_ = c.Error(err)
		}
	}()

	resp.AddRequestData(&req)

	opts := fetcher.FetchOptions{
		Url:                   req.Url,
		Strat:                 req.HeadlessStrategy,
		HeadlessRandomPercent: req.HeadlessRandomPercent,
		ForceRefresh:          req.ForceRefresh,
		UrlParser:             req.Parser,
		SkipRobotsCheck:       req.SkipRobotsCheck,
		TraceId:               traceId,
	}

	data, triedOptions, err := fetchData(c.Request.Context(), opts)

	resp.AddFetchedData(triedOptions, &data)

	if err != nil && data.StatusCode == 0 {
		return
	}

	parsed, err := parseData(data, req.Parser)
	if err != nil {
		return
	}
	zap.S().Debug("Website data parsing successful")

	resp.AddParsedData(&parsed)

	if cloudflareRegex.MatchString(resp.Parsed.FullText) ||
		(strings.Contains(resp.Parsed.Header, "Sorry you have been blocked") && strings.Contains(resp.Parsed.Header, "Cloudflare")) {
		zap.S().Debug("Cloudflare ban detected")
		err = errors.NewCloudflareBanError(map[string]any{})
	}
}

var cloudflareRegex = regexp.MustCompile(
	`.*Verifying you are human.*This may take a few seconds.*`,
)

func parseData(
	data dto.FetcherResult,
	parser enum.ContentParserType,
) (parsed dto.ParserResult, err error) {
	parsed, err = state.AppState.Parser.FullParse(
		io.NopCloser(strings.NewReader(data.Content)),
		data.Certificate,
		data.Url,
		parser,
	)
	return parsed, err
}
