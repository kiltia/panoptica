package v1routes

import (
	"io"
	"strings"

	"crawler/internal/fetcher"
	"crawler/internal/log"
	"crawler/internal/parser"
	"crawler/internal/server/dto/table"
	"crawler/internal/state"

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
//	@param		request	query		table.TableRequest false	"Query params"
//
//	@success	200		{object}	table.TableResponse
//
//	@router		/table [get]
//
//	@security	ApiKeyAuth
func GetTable(c *gin.Context) {
	traceId := c.GetString("trace_id")
	l := log.L().Tag(log.TagProcessingRequest).TraceId(traceId)
	request := table.TableRequest{}
	resp := table.TableResponse{}

	defer c.Set("resp", &resp)

	err := request.FromContext(c)
	if err != nil {
		_ = c.Error(err).SetType(gin.ErrorTypeBind)
		return
	}
	log.S.Debug("Query parameters validation successful", l)

	resp.AddRequestData(&request)

	opts := request.FormOptions(traceId)

	data, triedOptions, err := fetchData(opts, l)

	resp.AddFetchedData(triedOptions, &data)
	if err != nil {
		_ = c.Error(err)
		return
	}

	log.S.Debug("Website data fetching successful", l)

	parsed, err := parseTableData(
		data,
		request.ClassNames,
		request.UnwrapLinks,
	)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err)
		return
	}
	log.S.Debug("Website data parsing successful", l)

	resp.AddParsedData(parsed.ParsedTables)
}

func getTableQuery(c *gin.Context) (query table.TableRequest, err error) {
	if err = c.ShouldBindQuery(&query); err != nil {
		return table.TableRequest{}, err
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
) (parsed parser.TableParseData, err error) {
	parsed, err = state.AppState.Parser.ParseTables(
		io.NopCloser(strings.NewReader(data.Content)),
		classNames,
		unwrapLinks,
	)
	return parsed, err
}
