package handlers

import (
	"context"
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
	ctx := c.Request.Context()
	out := &models.TableResponse{}
	out.AddRequestData(in)

	opts := fetcher.FetchOptions{
		Url:             in.URL,
		Strat:           in.HeadlessStrategy,
		ForceRefresh:    in.ForceRefresh,
		SkipRobotsCheck: in.SkipRobotsCheck,
	}
	data, triedOptions, err := fetchData(ctx, opts)
	out.AddFetchedData(triedOptions, &data)
	if err != nil {
		return out, err
	}

	otelzap.Ctx(ctx).Debug("Website data fetching successful")

	parsed, err := parseTableData(
		ctx,
		data,
		in.ClassNames,
		in.UnwrapLinks,
	)
	if err != nil {
		return out, err
	}
	otelzap.Ctx(ctx).Debug("Website data parsing successful")

	out.AddParsedData(parsed.ParsedTables)
	return out, nil
}

func parseTableData(
	ctx context.Context,
	data models.FetcherResult,
	classNames []string,
	unwrapLinks bool,
) (parsed models.TableParseData, err error) {
	parsed, err = state.AppState.Parser.ParseTables(
		ctx,
		io.NopCloser(strings.NewReader(data.Content)),
		classNames,
		unwrapLinks,
	)
	return parsed, err
}
