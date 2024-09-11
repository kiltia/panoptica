package v1routes

import (
	"io"
	"regexp"
	"strings"

	"crawler/internal/errors"
	"crawler/internal/fetcher"
	"crawler/internal/log"
	"crawler/internal/parser"
	"crawler/internal/server/dto"
	"crawler/internal/state"

	"github.com/gin-gonic/gin"
)

// Parse controller.
//
//	@summary	Fetch and parse website content
//	@tags		crawling
//	@accept		plain
//
//	@produce	json
//
//	@param		request	query		dto.FullParseRequest false	"Query params"
//
//	@success	200		{object}	dto.FullParseResponse
//
//	@router		/parse [get]
//
//	@security	ApiKeyAuth
func GetParse(c *gin.Context) {
	traceId := c.GetString("trace_id")
	logObject := log.L{
		Event:   log.LogEventProcessingRequest,
		TraceId: traceId,
	}
	var resp dto.FullParseResponse

	query, err := getParseQuery(c)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err).SetType(gin.ErrorTypeBind)
		return
	}
	log.S.Debugw("Query parameters validation successful", logObject)

	resp.Request = query
	resp.OriginalUrl = query.Url
	resp.Parser = query.Parser

	opts := fetcher.FetchOptions{
		Url:                   query.Url,
		Strat:                 query.HeadlessStrategy,
		HeadlessRandomPercent: query.HeadlessRandomPercent,
		ForceRefresh:          query.ForceRefresh,
		Tag:                   query.Tag,
		UrlParser:             query.Parser,
		SkipRobotsCheck:       query.SkipRobotsCheck,
		TraceId:               traceId,
	}
	data, cached, triedOptions, err := fetchData(opts)

	if err != nil && data.StatusCode == 0 {
		c.Set("resp", resp)
		_ = c.Error(err)
		return
	}
	log.S.Debugw("Website data fetching successful", logObject)

	resp.TriedUrlOptions = triedOptions
	resp.FinalUrl = data.FinalUrl
	resp.RedirectChain = data.Redirects
	resp.Status = data.StatusCode
	resp.HeadlessUsed = data.HeadlessUsed
	resp.RequestUserAgent = data.UserAgent
	resp.ResponseSize = data.ResponseSize
	resp.ResponseTime = data.ResponseTime
	resp.RobotsTxt = data.RobotsTxt

	if cached != nil {
		resp.Cache = *cached
	}

	resp.Headers = map[string]string{}
	for name := range data.Headers {
		resp.Headers[name] = data.Headers.Get(name)
	}
	resp.RequestHeaders = map[string]string{}
	for name := range data.RequestHeaders {
		resp.RequestHeaders[name] = data.RequestHeaders.Get(name)
	}

	parsed, err := parseFullData(data, query.Parser)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err)
		return
	}
	log.S.Debugw("Website data parsing successful", logObject)

	resp.Encoding = data.Encoding
	resp.Certificate = parsed.CertificateInfo
	resp.Parsed = parsed.HtmlData
	c.Set("resp", resp)

	if cloudflareRegex.MatchString(resp.Parsed.FullText) {
		err := errors.NewCloudflareBanError(map[string]any{})
		_ = c.Error(err)
	}
}

var cloudflareRegex = regexp.MustCompile(
	`.*Verifying you are human.*This may take a few seconds.*`,
)

func getParseQuery(c *gin.Context) (query dto.FullParseRequest, err error) {
	if err = c.ShouldBindQuery(&query); err != nil {
		return dto.FullParseRequest{}, err
	}
	if query.Parser == "" {
		query.Parser = parser.ContentParserHtml
	}
	if query.HeadlessStrategy == fetcher.HeadlessStrategyRandom {
		if query.HeadlessRandomPercent == 0 {
			query.HeadlessRandomPercent = 50
		}
	}
	return query, err
}

func parseFullData(
	data fetcher.FetchData,
	parser parser.ContentParserType,
) (parsed parser.FullParseData, err error) {
	parsed, err = state.AppState.Parser.FullParse(
		io.NopCloser(strings.NewReader(data.Content)),
		data.Certificate,
		data.FinalUrl,
		parser,
	)
	return parsed, err
}
