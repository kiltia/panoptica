package v1routes

import (
	"io"
	"net/http"
	"strings"

	"crawler/internal/fetcher"
	"crawler/internal/log"
	"crawler/internal/parser"
	"crawler/internal/server/dto"
	"crawler/internal/state"
	"crawler/internal/util"

	"github.com/gin-gonic/gin"
)

// Parse controller.
//
//	@summary	Find all tables by class names and parse them
//	@tags		crawling
//	@accept		plain
//
//	@produce	json
//
//	@param		request	query		dto.TableRequest false	"Query params"
//
//	@success	200		{object}	dto.TableResponse
//
//	@router		/table [get]
//
//	@security	ApiKeyAuth
func GetTable(c *gin.Context) {
	traceId := c.GetString("trace_id")
	logObject := log.L{
		Event:   log.LogEventProcessingRequest,
		TraceId: traceId,
	}
	resp := dto.TableResponse{}

	query, err := getTableQuery(c)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err).SetType(gin.ErrorTypeBind)
		return
	}
	log.S.Debugw("Query parameters validation successful", logObject)

	resp.Request = query
	resp.OriginalUrl = query.Url

	opts := fetcher.FetchOptions{
		Url:                   query.Url,
		Strat:                 query.HeadlessStrategy,
		HeadlessRandomPercent: query.HeadlessRandomPercent,
		ForceRefresh:          query.ForceRefresh,
		Tag:                   query.Tag,
		TraceId:               traceId,
	}
	data, cached, triedOptions, err := fetchData(opts)
	resp.TriedUrlOptions = triedOptions
	resp.Cache = cached
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err)
		return
	}
	log.S.Debugw("Website data fetching successful", logObject)

	resp.FinalUrl = data.FinalUrl
	resp.Headers = map[string]string{}
	for name := range data.Headers {
		resp.Headers[name] = data.Headers.Get(name)
	}
	resp.RequestHeaders = map[string]string{}
	for name := range data.RequestHeaders {
		resp.RequestHeaders[name] = data.RequestHeaders.Get(name)
	}
	resp.RedirectChain = data.Redirects
	resp.Status = data.StatusCode
	resp.HeadlessUsed = data.HeadlessUsed
	resp.RequestUserAgent = data.UserAgent
	resp.ResponseSize = data.ResponseSize

	parsed, encoding, err := parseTableData(
		data,
		query.ClassNames,
		query.UnwrapLinks,
	)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err)
		return
	}
	log.S.Debugw("Website data parsing successful", logObject)

	resp.Encoding = encoding
	resp.Parsed = parsed.ParsedTables

	c.JSON(http.StatusOK, resp)
}

func getTableQuery(c *gin.Context) (query dto.TableRequest, err error) {
	if err = c.ShouldBindQuery(&query); err != nil {
		return dto.TableRequest{}, err
	}
	if query.HeadlessStrategy == fetcher.HeadlessStrategyRandom {
		if query.HeadlessRandomPercent == 0 {
			query.HeadlessRandomPercent = 50
		}
	}
	return query, err
}

func parseTableData(
	data fetcher.FetchData,
	classNames []string,
	unwrapLinks bool,
) (parsed parser.TableParseData, encoding string, err error) {
	content, encoding, err := util.ToUtf8(
		data.Headers,
		[]byte(data.Content),
	)
	if err != nil {
		return parsed, encoding, err
	}
	parsed, err = state.AppState.Parser.ParseTables(
		io.NopCloser(strings.NewReader(content)),
		classNames,
		unwrapLinks,
	)
	return parsed, encoding, err
}
