package urls

import (
	"net/url"
	"path"
	"slices"
	"strings"
)

var UsefulExtensions = []string{
	".html",
	".css",
	".js",
	".htm",

	".json",
	".xml",
	".csv",

	".php",
	".asp",
	".aspx",
	".jsp",

	".scss",
	".less",
	".ts",
	".jsx",
}

func isSubdomainOfDomain(domain url.URL, sub url.URL) bool {
	domainParts := strings.Split(ExtractDomain(domain), ".")
	subParts := strings.Split(ExtractDomain(sub), ".")

	if domainParts[0] == "www" {
		domainParts = domainParts[1:]
	}
	if subParts[0] == "www" {
		subParts = subParts[1:]
	}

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
	finalURL, err := ParseRawURL(cu.ResolvedURL)
	if err != nil {
		return false
	}
	pathExt := path.Ext(finalURL.Path)
	extOk := pathExt == "" || slices.Contains(UsefulExtensions, pathExt)

	return finalURL.Hostname() != "" &&
		isSubdomainOfDomain(hostURL, *finalURL) &&
		cu.TagName == "a" && cu.AnchorText != nil &&
		cu.Type == "href" && finalURL.Fragment == "" &&
		extOk && cu.ResolvedURL != hostURL.String()
}
