package dto

import (
	"net/url"
	"strings"

	"crawler/pkg/util"
)

type CrawledUrl struct {
	Original   string        `json:"original"`
	FinalUrl   string        `json:"url"`
	Type       string        `json:"type"`
	TagName    string        `json:"tag_name"`
	AnchorText *string       `json:"anchor_text"`
	Attributes AttributeInfo `json:"attributes"`
	PathText   string        `json:"-"`
}

func (cu CrawledUrl) isSubdomainOfDomain(hostUrl string) bool {
	hostURL, _ := url.Parse(hostUrl)
	finalURL, _ := url.Parse(cu.FinalUrl)
	partsTarget := strings.Split(finalURL.Hostname(), ".")
	partsDomain := strings.Split(hostURL.Hostname(), ".")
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

func (cu CrawledUrl) IsUseful(hostUrl string) bool {
	finalURL, _ := url.Parse(cu.FinalUrl)
	return finalURL.Hostname() != "" && cu.isSubdomainOfDomain(hostUrl) &&
		cu.Type == "href" &&
		!util.Contains(util.IgnoredExtensions, cu.Original)
}

func (cu CrawledUrl) AsDiscovererInput() (string, string) {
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
