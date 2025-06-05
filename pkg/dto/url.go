package dto

import (
	"net/url"
	"regexp"
	"strings"
)

type ScrapedUrl struct {
	Original   string        `json:"original"`
	FinalUrl   string        `json:"url"`
	Type       string        `json:"type"`
	TagName    string        `json:"tag_name"`
	AnchorText *string       `json:"anchor_text"`
	Attributes AttributeInfo `json:"attributes"`
	PathText   string        `json:"-"`
}

var extensionRegex = regexp.MustCompile(`\.[a-zA-Z0-9]{2,5}(?:\?.*)?(?:#.*)?$`)
var usefulExtensions = []string{
	"html", "htm", // Web pages
	"pdf",         // Documents and reports
	"txt",         // Plain text files
	"xml",         // Structured data
	"json",        // API data and configurations
	"csv",         // Tabular data
	"md",          // Markdown documentation
	"doc", "docx", // Word documents
	"rtf",        // Rich text format
	"odt", "ods", // OpenDocument formats
	"css", // May contain branding info in comments
	"js",  // May contain metadata in comments
}

func (cu ScrapedUrl) sameDomain(hostUrl url.URL) bool {
	finalUrl, _ := url.Parse(cu.FinalUrl)
	partsTarget := strings.Split(finalUrl.Hostname(), ".")
	partsDomain := strings.Split(hostUrl.Hostname(), ".")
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

func (cu ScrapedUrl) IsUseful(hostUrl url.URL) bool {
	finalURL, _ := url.Parse(cu.FinalUrl)
	hostUrl.Fragment = ""

	var okExt bool
	if extensionRegex.MatchString(finalURL.Path) {
		for _, ext := range usefulExtensions {
			if strings.HasSuffix(finalURL.Path, ext) {
				okExt = true
				break
			}
		}
	} else {
		okExt = true
	}
	return finalURL.Hostname() != "" && cu.sameDomain(hostUrl) &&
		cu.Type == "href" &&
		okExt && cu.FinalUrl != hostUrl.String()
}

func (cu ScrapedUrl) AsDiscovererInput() (string, string) {
	anchorText := ""
	if cu.AnchorText != nil {
		anchorText = *cu.AnchorText
	}
	return anchorText, getPathText(cu.FinalUrl)
}

type AttributeInfo struct {
	Rel      *string `json:"rel"`
	HrefLang *string `json:"hreflang"`
	Title    *string `json:"title"`
	Type     *string `json:"type"`
	Alt      *string `json:"alt"`
	Sizes    *string `json:"sizes"`
}
