package v1routes

import (
	"io"
	"regexp"
	"strings"

	"crawler/internal/errors"
	"crawler/internal/fetcher"
	"crawler/internal/log"
	"crawler/internal/parser"
	"crawler/internal/server/dto/parse"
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
	l := log.L().Tag(log.TagProcessingRequest).TraceId(traceId)
	var resp parse.ParseResponse
	var request parse.ParseRequest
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

	if err != nil && data.StatusCode == 0 {
		_ = c.Error(err)
		return
	}

	parsed, err := parseData(data, request.Parser)
	if err != nil {
		_ = c.Error(err)
		return
	}
	log.S.Debug("Website data parsing successful", l)

	resp.AddParsedData(&parsed)

	if cloudflareRegex.MatchString(resp.Parsed.FullText) {
		err := errors.NewCloudflareBanError(map[string]any{})
		_ = c.Error(err)
	}
}

var cloudflareRegex = regexp.MustCompile(
	`.*Verifying you are human.*This may take a few seconds.*`,
)

func getQuery(c *gin.Context) (query parse.ParseRequest, err error) {
	if err = c.ShouldBindQuery(&query); err != nil {
		return parse.ParseRequest{}, err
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

func parseData(
	data fetcher.FetchData,
	parser parser.ContentParserType,
) (parsed parser.ParseData, err error) {
	parsed, err = state.AppState.Parser.FullParse(
		io.NopCloser(strings.NewReader(data.Content)),
		data.Certificate,
		data.FinalUrl,
		parser,
	)
	return parsed, err
}
