// Package headers contains utility entities for working with HTTP headers.
package headers

import "maps"

const (
	HeadlessUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36"
	SimpleUserAgent   = "Mozilla/5.0 (compatible; Orbbot/1.1;)"
)

var commonHeaders = map[string]any{
	"Accept":                    "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8",
	"Accept-Encoding":           "gzip, deflate",
	"Accept-Language":           "en-US,en;q=0.9",
	"Upgrade-Insecure-Requests": "1",
	"Sec-Fetch-Dest":            "document",
	"Sec-Fetch-Mode":            "navigate",
	"Sec-Fetch-Site":            "none",
	"Sec-Fetch-User":            "?1",
	"Cache-Control":             "max-age=60",
}

func SimpleClientHeaders() map[string]string {
	headers := make(map[string]string, len(commonHeaders))
	for k, v := range commonHeaders {
		headers[k] = v.(string)
	}
	headers["User-Agent"] = SimpleUserAgent
	return headers
}

func HeadlessClientHeaders() map[string]any {
	headers := make(map[string]any, len(commonHeaders))
	maps.Copy(headers, commonHeaders)
	headers["User-Agent"] = HeadlessUserAgent
	return headers
}
