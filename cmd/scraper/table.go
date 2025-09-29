package main

// import (
// 	"context"

// 	"crawler/pkg/scraper"

// 	"crawler/pkg/urls"
// 	"crawler/pkg/urls/urlparse"
// 	"github.com/gin-gonic/gin"
// 	"github.com/uptrace/opentelemetry-go-extra/otelzap"
// )

// func GetTable(
// 	c *gin.Context,
// 	in *scraper.TableRequest,
// ) (*scraper.TableResponse, error) {
// 	ctx := c.Request.Context()
// 	out := &scraper.TableResponse{}
// 	out.AddRequestData(in)

// 	opts := scraper.FetchOptions{
// 		URL:             in.URL,
// 		Strat:           in.HeadlessStrategy,
// 		ForceRefresh:    in.ForceRefresh,
// 		SkipRobotsCheck: in.SkipRobotsCheck,
// 	}
// 	data, triedOptions, err := func() (data scraper.FetchResult, triedOptions []string, err error) {
// 		parsedURL, err := urlparse.Parse(opts.URL)
// 		if err != nil {
// 			return data, triedOptions, err
// 		}
// 		urlOptions, err := urls.GetURLOptions(parsedURL)
// 		if err != nil {
// 			return data, triedOptions, err
// 		}
// 		otelzap.S().Ctx(ctx).Debugw("URL variants", "variants", urlOptions)
// 		for _, tryURL := range urlOptions {
// 			triedOptions = append(triedOptions, tryURL.String())
// 			data, err = Scraper.Fetch(ctx, &tryURL, opts)
// 			if err == nil {
// 				break
// 			}
// 		}
// 		return data, triedOptions, err
// 	}()
// 	out.AddFetchedData(triedOptions, &data)
// 	if err != nil {
// 		return out, err
// 	}

// 	otelzap.Ctx(ctx).Debug("Website data fetching successful")

// 	parsed, err := parseTableData(
// 		ctx,
// 		data,
// 		in.ClassNames,
// 		in.UnwrapLinks,
// 	)
// 	if err != nil {
// 		return out, err
// 	}
// 	otelzap.Ctx(ctx).Debug("Website data parsing successful")

// 	out.AddParsedData(parsed.ParsedTables)
// 	return out, nil
// }

// func parseTableData(
// 	ctx context.Context,
// 	data scraper.FetchResult,
// 	classNames []string,
// 	unwrapLinks bool,
// ) (parsed scraper.TableParseData, err error) {
// 	parsed, err = state.AppState.Scraper.ParseTables(
// 		ctx,
// 		data,
// 		classNames,
// 		unwrapLinks,
// 	)
// 	return parsed, err
// }
