package routes

import (
	"io"
	"net/http"
	"net/url"
	"strings"

	"crawler/internal/cache"
	"crawler/internal/fetcher"
	"crawler/internal/parser/contparser"
	"crawler/internal/server/dto"
	"crawler/internal/state"
	"crawler/internal/util"

	"github.com/gin-gonic/gin"
)

func GetParse(c *gin.Context) {
	var query dto.CrawlerRequest
	var resp dto.CrawlerResponse
	if err := c.ShouldBindQuery(&query); err != nil {
		c.Set("resp", resp)
		_ = c.Error(err).SetType(gin.ErrorTypeBind)
		return
	}
	if query.Parser == "" {
		query.Parser = contparser.ContentParserHtml
	}

	resp.OriginalUrl = query.Url
	resp.Parser = query.Parser

	tryUrls, variants, err := getUrlsToTry(query.Url)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err)
		return
	}

	var data fetcher.FetchData
	var cacheResponse *cache.CacheResponse
	for i, tryUrl := range tryUrls {
		resp.TriedUrlOptions = append(resp.TriedUrlOptions, variants[i])
		// TODO(sokunkov): Add tag, service, mod params
		cacheResponse, err = state.AppState.MongoClient.Get(
			tryUrl,
			"",
			"",
			"",
		)
		if err != nil {
			c.Set("resp", resp)
			_ = c.Error(err)
			return
		}
		if cacheResponse.IsFromCache {
			(&data).FromCache(cacheResponse.Data)
			break
		}
		data, err = state.AppState.Fetcher.Fetch(tryUrl, query.HeadlessBrowser)
		if err == nil {
			cacheResponse, err = state.AppState.MongoClient.Add(
				tryUrl,
				data.ToCache(),
				"",
				"",
				"",
			)
			if err != nil {
				c.Set("resp", resp)
				_ = c.Error(err)
				return
			}
			break
		}
	}

	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err)
		return
	}

	content, contentEncoding, err := util.ToUtf8(
		data.Headers,
		[]byte(data.Content),
	)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err)
		return
	}

	resp.FinalUrl = query.Url
	if len(data.Redirects) > 0 {
		resp.FinalUrl = data.Redirects[len(data.Redirects)-1]
	}
	resp.Headers = map[string]string{}
	for name := range data.Headers {
		resp.Headers[name] = data.Headers.Get(name)
	}
	resp.RedirectChain = data.Redirects
	resp.Status = data.StatusCode
	resp.HeadlessUsed = data.HeadlessUsed
	resp.RequestUserAgent = data.UserAgent
	resp.ResponseSize = data.ResponseSize
	resp.Encoding = contentEncoding

	parsed, err := state.AppState.Parser.Parse(
		io.NopCloser(strings.NewReader(content)),
		data.Certificate,
		resp.FinalUrl,
		contparser.ContentParserHtml,
	)
	if err != nil {
		c.Set("resp", resp)
		_ = c.Error(err)
		return
	}

	resp.Certificate = parsed.CertificateInfo
	resp.Parsed = parsed.ParsedBody
	resp.Cache = *cacheResponse

	c.JSON(http.StatusOK, resp)
}

type urlVariant struct {
	Scheme string
	Prefix string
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
