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
//	@param		request	query		parse.ParseRequest false	"Query params"
//
//	@success	200		{object}	parse.ParseResponse
//
//	@router		/parse [get]
//
//	@security	ApiKeyAuth
func GetParse(c *gin.Context) {
	traceId := c.GetString("trace_id")
	l := log.L().Tag(log.TagProcessingRequest).TraceId(traceId)
	var resp parse.ParseResponse
	var request parse.ParseRequest
	err := request.FromContext(c)
	if err != nil {
		_ = c.Error(err).SetType(gin.ErrorTypeBind)
		return
	}
	log.S.Debug("Query parameters validation successful", l)

	defer func() {
		c.Set("resp", resp)
		if err != nil {
			_ = c.Error(err)
		}
	}()

	resp.AddRequestData(&request)

	opts := request.FormOptions(traceId)

	data, triedOptions, err := fetchData(c.Request.Context(), opts, l)

	resp.AddFetchedData(triedOptions, &data)

	if err != nil && data.StatusCode == 0 {
		return
	}

	parsed, err := parseData(data, request.Parser)
	if err != nil {
		return
	}
	log.S.Debug("Website data parsing successful", l)

	resp.AddParsedData(&parsed)

	if cloudflareRegex.MatchString(resp.Parsed.FullText) ||
		(strings.Contains(resp.Parsed.Header, "Sorry you have been blocked") && strings.Contains(resp.Parsed.Header, "Cloudflare")) {
		log.S.Debug("Cloudflare ban detected", l)
		err = errors.NewCloudflareBanError(map[string]any{})
	}
}

var cloudflareRegex = regexp.MustCompile(
	`.*Verifying you are human.*This may take a few seconds.*`,
)

func parseData(
	data fetcher.FetchData,
	parser parser.ContentParserType,
) (parsed parser.ParseData, err error) {
	parsed, err = state.AppState.Parser.FullParse(
		io.NopCloser(strings.NewReader(data.Content)),
		data.Certificate,
		data.Url,
		parser,
	)
	return parsed, err
}
