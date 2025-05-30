package handlers

import (
	"io"
	"strings"

	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/state"
	"crawler/pkg/dto"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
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
	req := dto.TableRequest{}
	resp := dto.TableResponse{}

	defer c.Set("resp", &resp)

	err := req.FromContext(c)
	if err != nil {
		_ = c.Error(err).SetType(gin.ErrorTypeBind)
		return
	}
	zap.S().Debug("Query parameters validation successful")

	resp.AddRequestData(&req)

	opts := fetcher.FetchOptions{
		Url:                   req.Url,
		Strat:                 req.HeadlessStrategy,
		HeadlessRandomPercent: req.HeadlessRandomPercent,
		ForceRefresh:          req.ForceRefresh,
		SkipRobotsCheck:       req.SkipRobotsCheck,
		TraceId:               traceId,
	}

	data, triedOptions, err := fetchData(c.Request.Context(), opts)

	resp.AddFetchedData(triedOptions, &data)
	if err != nil {
		_ = c.Error(err)
		return
	}

	zap.S().Debug("Website data fetching successful")

	parsed, err := parseTableData(
		data,
		req.ClassNames,
		req.UnwrapLinks,
	)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err)
		return
	}
	zap.S().Debug("Website data parsing successful")

	resp.AddParsedData(parsed.ParsedTables)
}

func parseTableData(
	data dto.FetcherResult,
	classNames []string,
	unwrapLinks bool,
) (parsed dto.TableParseData, err error) {
	parsed, err = state.AppState.Parser.ParseTables(
		io.NopCloser(strings.NewReader(data.Content)),
		classNames,
		unwrapLinks,
	)
	return parsed, err
}
