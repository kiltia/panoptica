package routes

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"crawler/internal/config"
	"crawler/internal/fetcher"
	"crawler/internal/parser/contparser"
	"crawler/internal/server/dto"
	"crawler/internal/state"

	"github.com/gin-gonic/gin"
)

func GetParse(c *gin.Context) {
	var query dto.CrawlerRequest
	if err := c.ShouldBindQuery(&query); err != nil {
		// NOTE(evgenymng): this doesn't look right
		_ = c.Error(err).SetType(gin.ErrorTypeBind)
		return
	}

	if config.AppConfig.ApiKey != "" &&
		query.ApiKey != config.AppConfig.ApiKey {
		_ = c.Error(fmt.Errorf("Access denied"))
		return
	}

	var data fetcher.FetchData
	var err error
	var headlessUsed bool
	var userAgent string
	if query.HeadlessBrowser == dto.HeadlessStrategyTrue {
		headlessUsed = true
		userAgent = config.AppConfig.Fetcher.Headless.UserAgent
		data, err = state.AppState.Fetcher.HeadlessFetch(query.Url)
	} else {
		headlessUsed = false
		userAgent = config.AppConfig.Fetcher.Simple.UserAgent
		data, err = state.AppState.Fetcher.SimpleFetch(query.Url)
	}
	if err != nil {
		_ = c.Error(err)
		return
	}

	parsed, err := state.AppState.Parser.Parse(
		io.NopCloser(strings.NewReader(data.Content)),
		data.Certificate,
		query.Url,
		contparser.ContentParserHtml,
	)
	if err != nil {
		_ = c.Error(err)
		return
	}

	headers := make(map[string]string, 0)
	for name := range data.Header {
		headers[name] = data.Header.Get(name)
	}

	finalUrl := query.Url
	if len(data.Redirects) > 0 {
		finalUrl = data.Redirects[len(data.Redirects)-1]
	}

	resp := dto.CrawlerResponse{
		OriginalUrl:      query.Url,
		Cache:            dto.CacheInfo{},
		Parser:           contparser.ContentParserHtml,
		FinalUrl:         finalUrl,
		RedirectChain:    data.Redirects,
		Status:           data.StatusCode,
		ResponseSize:     0,       // TODO(evgenymng): save response size
		Headers:          headers,
		Encoding:         nil,     // TODO(evgenymng): what?
		Certificate:      parsed.CertificateInfo,
		HeadlessUsed:     headlessUsed,
		RequestUserAgent: userAgent,
		Parsed:           parsed.ParsedBody,
		TriedUrlOptions:  []string{}, // TODO(evgenymng): later
	}
	c.JSON(http.StatusOK, resp)
}
