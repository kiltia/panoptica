package v1routes

import (
	"io"
	"net/http"
	"net/url"
	"strings"

	"crawler/internal/errors"
	"crawler/internal/fetcher"
	"crawler/internal/fetcher/cache"
	"crawler/internal/log"
	"crawler/internal/parser"
	"crawler/internal/parser/contparser"
	"crawler/internal/server/dto"
	"crawler/internal/state"
	"crawler/internal/util"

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
//	@param		request	query		dto.CrawlerRequest false	"Query params"
//
//	@success	200		{object}	dto.CrawlerResponse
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
	var resp dto.CrawlerResponse

	query, err := getQuery(c)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err).SetType(gin.ErrorTypeBind)
		return
	}
	log.S.Debugw("Query parameters validation successful", logObject)

	resp.Request = query
	resp.OriginalUrl = query.Url
	resp.Parser = query.Parser

	data, cached, triedOptions, err := fetchData(query, traceId)
	resp.TriedUrlOptions = triedOptions
	if cached != nil {
		resp.Cache = *cached
	}
	if err != nil && data.Content == "" {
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

	parsed, encoding, err := parseData(data, query.Parser)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err)
		return
	}
	log.S.Debugw("Website data parsing successful", logObject)

	resp.Encoding = encoding
	resp.Certificate = parsed.CertificateInfo
	resp.Parsed = parsed.ParsedBody

	c.JSON(http.StatusOK, resp)
}

func getQuery(c *gin.Context) (query dto.CrawlerRequest, err error) {
	if err = c.ShouldBindQuery(&query); err != nil {
		return dto.CrawlerRequest{}, err
	}
	if query.Parser == "" {
		query.Parser = contparser.ContentParserHtml
	}
	if query.HeadlessStrategy == fetcher.HeadlessStrategyRandom {
		if query.HeadlessRandomPercent == 0 {
			query.HeadlessRandomPercent = 50
		}
	}
	return query, err
}

type urlVariant struct {
	Scheme string
	Prefix string
}

func fetchData(
	query dto.CrawlerRequest,
	traceId string,
) (
	data fetcher.FetchData,
	cached *cache.CacheResponse,
	triedOptions []string,
	err error,
) {
	tryUrls, variants, err := getUrlsToTry(query.Url)
	if err != nil {
		return data, cached, triedOptions, err
	}
	for i, tryUrl := range tryUrls {
		triedOptions = append(triedOptions, variants[i])
		opts := fetcher.FetchOptions{
			Strat:                 query.HeadlessStrategy,
			HeadlessRandomPercent: query.HeadlessRandomPercent,
			ForceRefresh:          query.ForceRefresh,
			Tag:                   query.Tag,
			TraceId:               traceId,
			SkipRobotsCheck:       query.SkipRobotsCheck,
		}
		data, cached, err = state.AppState.Fetcher.Fetch(tryUrl, opts)
		if cerr, ok := err.(*errors.CrawlerError); ok {
			if !cerr.Retryable {
				break
			}
		} else {
			break
		}
	}
	return data, cached, triedOptions, err
}

// Tries different variants of an [origUrl]:
// different schemas, w/ and w/o "www" prefix.
func getUrlsToTry(origUrl string) (
	urlsToTry []string,
	variants []string,
	err error,
) {
	pairs := []urlVariant{
		{"http", ""},
		{"http", "www."},
		{"https", ""},
		{"https", "www."},
	}
	parsedUrl, err := url.Parse(origUrl)
	if err != nil {
		return nil, nil, err
	}

	if !parsedUrl.IsAbs() {
		parsedUrl, err = url.Parse("http://" + origUrl)
		if err != nil {
			return nil, nil, err
		}
	}

	urlsToTry = append(urlsToTry, parsedUrl.String())
	host := parsedUrl.Host
	if strings.HasPrefix(parsedUrl.Host, "www.") {
		host = strings.TrimPrefix(host, "www.")
		pairs = removePair(pairs, parsedUrl.Scheme, "www.")
	} else {
		pairs = removePair(pairs, parsedUrl.Scheme, "")
	}
	for _, pair := range pairs {
		currentUrl := *parsedUrl
		currentUrl.Scheme = pair.Scheme
		currentUrl.Host = pair.Prefix + host
		urlsToTry = append(urlsToTry, currentUrl.String())
	}

	variants = append(variants, "original")
	for _, pair := range pairs {
		variants = append(variants, pair.Scheme+"_"+pair.Prefix)
	}
	return urlsToTry, variants, nil
}

func removePair(pairs []urlVariant, scheme string, prefix string) []urlVariant {
	newPairs := []urlVariant{}
	for _, pair := range pairs {
		if pair.Scheme != scheme || pair.Prefix != prefix {
			newPairs = append(newPairs, pair)
		}
	}
	return newPairs
}

func parseData(
	data fetcher.FetchData,
	parser contparser.ContentParserType,
) (parsed parser.ParsedResponse, encoding string, err error) {
	content, encoding, err := util.ToUtf8(
		data.Headers,
		[]byte(data.Content),
	)
	if err != nil {
		return parsed, encoding, err
	}
	parsed, err = state.AppState.Parser.Parse(
		io.NopCloser(strings.NewReader(content)),
		data.Certificate,
		data.FinalUrl,
		parser,
	)
	return parsed, encoding, err
}
