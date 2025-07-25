package urls

import (
	"net/url"
	"strings"
)

func ExtractDomain(input url.URL) string {
	host := input.Hostname()
	return strings.TrimPrefix(host, "www.")
}
