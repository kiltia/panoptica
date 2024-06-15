package routes

import (
	"io"
	"net/http"
	"net/url"
	"strings"

	"crawler/internal/cache"
	"crawler/internal/fetcher"
	"crawler/internal/logging"
	"crawler/internal/parser"
	"crawler/internal/parser/contparser"
	"crawler/internal/server/dto"
	"crawler/internal/state"
	"crawler/internal/util"

	"github.com/gin-gonic/gin"
)

func GetParse(c *gin.Context) {
	var resp dto.CrawlerResponse

	query, err := getQuery(c)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err).SetType(gin.ErrorTypeBind)
		return
	}
	logging.Logger.Debugw(
		"Query parameters validate successfully!",
		"event", "processing_request",
		"trace_id", c.GetString("traceId"),
	)

	resp.OriginalUrl = query.Url
	resp.Parser = query.Parser

	data, cache, triedOptions, err := fetchData(query)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err)
		return
	}
	logging.Logger.Debugw(
		"Data from website fetching successfully!",
		"event", "processing_request",
		"trace_id", c.GetString("traceId"),
	)

	parsed, encoding, err := parseData(query, data)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err)
		return
	}
	logging.Logger.Debugw(
		"Fetching data parsing successfully!",
		"event", "processing_request",
		"trace_id", c.GetString("traceId"),
	)

	resp.FinalUrl = data.FinalUrl
	resp.Headers = map[string]string{}
	for name := range data.Headers {
		resp.Headers[name] = data.Headers.Get(name)
	}
	resp.RedirectChain = data.Redirects
	resp.Status = data.StatusCode
	resp.HeadlessUsed = data.HeadlessUsed
	resp.RequestUserAgent = data.UserAgent
	resp.ResponseSize = data.ResponseSize
	resp.Encoding = encoding
	resp.Certificate = parsed.CertificateInfo
	resp.Parsed = parsed.ParsedBody
	resp.TriedUrlOptions = triedOptions
	resp.Cache = *cache

	c.JSON(http.StatusOK, resp)
}

func getQuery(c *gin.Context) (query dto.CrawlerRequest, err error) {
	if err = c.ShouldBindQuery(&query); err != nil {
		return dto.CrawlerRequest{}, err
	}
	if query.Parser == "" {
		query.Parser = contparser.ContentParserHtml
	}
	return query, err
}

type urlVariant struct {
	Scheme string
	Prefix string
}

func fetchData(
	query dto.CrawlerRequest,
) (data fetcher.FetchData, cache *cache.CacheResponse, triedOptions []string, err error) {
	tryUrls, variants, err := getUrlsToTry(query.Url)
	if err != nil {
		return data, cache, triedOptions, err
	}
	for i, tryUrl := range tryUrls {
		triedOptions = append(triedOptions, variants[i])
		// TODO(sokunkov): Add tag, service, mod params
		if !query.ForceRefresh {
			cache, err = state.AppState.MongoClient.Get(
				tryUrl,
				"",
				"",
				"",
			)
			if err != nil {
				return data, cache, triedOptions, err
			}
			if cache.IsFromCache {
				(&data).FromCache(cache.Data)
				break
			}
		}
		data, err = state.AppState.Fetcher.Fetch(tryUrl, query.HeadlessBrowser)
		if err == nil {
			cache, err = state.AppState.MongoClient.AddOrPut(
				tryUrl,
				data.ToCache(),
				"",
				"",
				"",
			)
			if err != nil {
				return data, cache, triedOptions, err
			}
			break
		}
	}
	return data, cache, triedOptions, err
}

// Tries different variants of an [originalUrl]:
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
	query dto.CrawlerRequest,
	data fetcher.FetchData,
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
		contparser.ContentParserHtml,
	)
	return parsed, encoding, err
}
