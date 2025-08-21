package handlers

import (
	"context"

	"crawler/internal/scraper/state"
	"crawler/pkg/scraper"

	"github.com/gin-gonic/gin"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func GetTable(
	c *gin.Context,
	in *scraper.TableRequest,
) (*scraper.TableResponse, error) {
	ctx := c.Request.Context()
	out := &scraper.TableResponse{}
	out.AddRequestData(in)

	opts := scraper.FetchOptions{
		URL:             in.URL,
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
	data scraper.FetcherResult,
	classNames []string,
	unwrapLinks bool,
) (parsed scraper.TableParseData, err error) {
	parsed, err = state.AppState.Scraper.ParseTables(
		ctx,
		data,
		classNames,
		unwrapLinks,
	)
	return parsed, err
}
