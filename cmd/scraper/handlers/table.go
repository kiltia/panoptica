package handlers

import (
	"io"
	"strings"

	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/state"
	"crawler/pkg/models"

	"github.com/gin-gonic/gin"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func GetTable(
	c *gin.Context,
	in *models.TableRequest,
) (*models.TableResponse, error) {
	out := &models.TableResponse{}
	out.AddRequestData(in)

	opts := fetcher.FetchOptions{
		Url:             in.URL,
		Strat:           in.HeadlessStrategy,
		ForceRefresh:    in.ForceRefresh,
		SkipRobotsCheck: in.SkipRobotsCheck,
	}
	data, triedOptions, err := fetchData(c, opts)
	out.AddFetchedData(triedOptions, &data)
	if err != nil {
		return out, err
	}

	otelzap.Ctx(c).Debug("Website data fetching successful")

	parsed, err := parseTableData(
		data,
		in.ClassNames,
		in.UnwrapLinks,
	)
	if err != nil {
		return out, err
	}
	otelzap.Ctx(c).Debug("Website data parsing successful")

	out.AddParsedData(parsed.ParsedTables)
	return out, nil
}

func parseTableData(
	data models.FetcherResult,
	classNames []string,
	unwrapLinks bool,
) (parsed models.TableParseData, err error) {
	parsed, err = state.AppState.Parser.ParseTables(
		io.NopCloser(strings.NewReader(data.Content)),
		classNames,
		unwrapLinks,
	)
	return parsed, err
}
