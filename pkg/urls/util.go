// Package urls contains utility functions for working with URLs.
package urls

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.uber.org/zap"
)

var UsefulExtensions = []string{
	".html",
	".css",
	".js",
}

func GetDomain(input url.URL) string {
	host := input.Hostname()
	return strings.TrimPrefix(host, "www.")
}

func isSubdomainOfDomain(domain url.URL, sub url.URL) bool {
	domainParts := strings.Split(GetDomain(domain), ".")
	subParts := strings.Split(GetDomain(sub), ".")

	diff := len(subParts) - len(domainParts)
	if diff < 0 {
		return false
	}
	for i := len(domainParts) - 1; i >= 0; i-- {
		if domainParts[i] != subParts[i+diff] {
			return false
		}
	}

	return true
}

func IsUseful(cu ScrapedURL, hostURL url.URL) bool {
	hostURL.Fragment = ""
	finalURL, err := ParseRawURL(cu.FinalURL())
	if err != nil {
		zap.S().
			Warnw("Error while parsing URL", "error", err, "url", cu.FinalURL())
		return false
	}
	pathExt := path.Ext(finalURL.Path)
	extOk := pathExt == "" || slices.Contains(UsefulExtensions, pathExt)

	return finalURL.Hostname() != "" &&
		isSubdomainOfDomain(hostURL, *finalURL) &&
		cu.TagName == "a" && cu.AnchorText != nil &&
		cu.Type == "href" &&
		extOk && cu.FinalURL() != hostURL.String()
}

// ExtractUsefulUrls extracts unique useful URLs from a list of URLs.
func ExtractUsefulUrls(
	originURL *url.URL,
	urls []ScrapedURL,
) []ScrapedURL {
	filtered := make(map[string]ScrapedURL, len(urls))
	for _, url := range urls {
		if IsUseful(url, *originURL) {
			filtered[url.URL] = url
		}
	}

	result := make([]ScrapedURL, 0, len(filtered))
	for _, value := range filtered {
		result = append(result, value)
	}
	return result
}

func ParseRawURL(rawURL string) (output *url.URL, err error) {
	output, err = url.ParseRequestURI(rawURL)
	if err != nil || output.Host == "" {
		output, err = url.ParseRequestURI("https://" + rawURL)
		if err != nil {
			return
		}
		output.Scheme = ""
	}

	return
}

func getPathText(finalURL string) string {
	parsedURL, _ := ParseRawURL(finalURL)
	urlString := fmt.Sprintf(
		"%s %s %s",
		parsedURL.Path,
		parsedURL.RawQuery,
		parsedURL.Fragment,
	)

	nonWordCharRegex := regexp.MustCompile(`[\W_]+`)
	urlString = nonWordCharRegex.ReplaceAllString(urlString, " ")

	spaceRegex := regexp.MustCompile(`\s+`)
	urlString = spaceRegex.ReplaceAllString(urlString, " ")

	urlString = strings.TrimSpace(urlString)

	return urlString
}
