package dto

import (
	"net/url"
	"strings"

	"crawler/pkg/util"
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

	var usefulExt bool
	for _, ext := range util.UsefulExtensions {
		if strings.HasSuffix(finalURL.Path, ext) {
			usefulExt = true
			break
		}
	}
	return finalURL.Hostname() != "" && cu.sameDomain(hostUrl) &&
		cu.Type == "href" &&
		usefulExt && cu.FinalUrl != hostUrl.String()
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
