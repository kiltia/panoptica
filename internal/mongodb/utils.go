package mongodb

import (
	"net/url"
	"strings"
)

func buildCacheKey(key *url.URL) (string, error) {

	host := key.Hostname()
	path := key.Path

	if strings.HasSuffix(path, "/") {
		path += "_"
	}

	if key.RawQuery != "" {
		path += "?" + url.QueryEscape(key.RawQuery)
	}

	scheme := key.Scheme + "_"
	finalKey := scheme + host + path
	finalKey += ".jbin.gz"
	return finalKey, nil
}
