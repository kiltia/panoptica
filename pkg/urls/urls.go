// Package urls contains utility functions for working with URLs.
package urls

import (
	"net/url"
	"path"
	"slices"
	"strings"

	"crawler/pkg/models"

	"go.uber.org/zap"
)

var UsefulExtensions = []string{
	".html",
}

func GetDomain(input string) (string, error) {
	if !strings.Contains(input, "://") {
		input = "http://" + input
	}
	parsedURL, err := url.Parse(input)
	if err != nil {
		zap.S().Errorw("Error while parsing URL", "error", err)
		return "", err
	}
	if parsedURL.Scheme == "" {
		parsedURL.Host = strings.Split(input, "/")[0]
	}

	return parsedURL.Host, nil
}

func sameDomain(cu models.ScrapedURL, otherURL url.URL) bool {
	finalURL, _ := url.Parse(cu.FinalURL)
	partsTarget := strings.Split(finalURL.Hostname(), ".")
	partsDomain := strings.Split(otherURL.Hostname(), ".")
	if len(partsDomain) > len(partsTarget) {
		return false
	}
	for i := range partsDomain {
		if partsDomain[len(partsDomain)-1-i] != partsTarget[len(partsTarget)-1-i] {
			return false
		}
	}
	return true
}

func IsUseful(cu models.ScrapedURL, hostURL url.URL) bool {
	finalURL, _ := url.Parse(cu.FinalURL)
	hostURL.Fragment = ""
	pathExt := path.Ext(finalURL.Path)
	extOk := pathExt == "" || slices.Contains(UsefulExtensions, pathExt)

	return finalURL.Hostname() != "" && sameDomain(cu, hostURL) &&
		cu.Type == "href" &&
		extOk && cu.FinalURL != hostURL.String()
}
