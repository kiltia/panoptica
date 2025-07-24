// Package middleware contains common middlewares.
package middleware

// NOTE(evgenymng): re-implement the metadata-writing middleware

// func respond(c *gin.Context, status int, obj any) {
// if c.Request.URL.Path == "/parse" {
// 	if resp, ok := obj.(parse.ParseResponse); ok {
// 		if !resp.Cache.IsFromCache {
// 			saveUrlMetadata(c, resp)
// 			if orig, err := url.Parse(resp.OriginalUrl); err == nil {
// 				if len(orig.Path) == 0 || orig.Path == "/" {
// 					saveDomainMetadata(c, resp)
// 				}
// 			}
// 		}
// 	}
// }
// }

// TODO(evgenymng): move to another middleware
//
// func saveUrlMetadata(c *gin.Context, resp parse.ParseResponse) {
// 	if config.C.Metadata.Output == "logs" {
// 		zap.S().Info("URL metadata")
// 	} else if config.C.Metadata.Output == "clickhouse" {
// 		state.AppState.ClickHouseClient.Push(c, resp.ToUrlMetadata())
// 	}
// }
//
// func saveDomainMetadata(c *gin.Context, resp parse.ParseResponse) {
// 	if config.C.Metadata.Output == "logs" {
// 		zap.S().Info("Domain metadata")
// 	} else if config.C.Metadata.Output == "clickhouse" {
// 		state.AppState.ClickHouseClient.Push(c, resp.ToDomainMetadata())
// 	}
// }
