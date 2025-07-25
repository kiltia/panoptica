package urls

import (
	"net/url"
	"strings"
)

type ShortURLInfo struct {
	URL        string `json:"url"`
	AnchorText string `json:"anchor_text"`
}

type RawURL = string

type ScrapedURL struct {
	Original   string        `json:"original"`
	URL        string        `json:"url"`
	Type       string        `json:"type"`
	TagName    string        `json:"tag_name"`
	AnchorText *string       `json:"anchor_text"`
	Attributes AttributeInfo `json:"attributes"`
	PathText   string        `json:"-"`
}

func (cu ScrapedURL) FinalURL() RawURL {
	if cu.URL == "" {
		return cu.Original
	} else {
		return cu.URL
	}
}

func (cu ScrapedURL) AsDiscovererInput() (string, string) {
	anchorText := ""
	if cu.AnchorText != nil {
		anchorText = *cu.AnchorText
	}
	return anchorText, getPathText(cu.URL)
}

func (cu ScrapedURL) AsShortURLInput() ShortURLInfo {
	anchorText := ""
	if cu.AnchorText != nil {
		anchorText = *cu.AnchorText
	}
	return ShortURLInfo{URL: cu.FinalURL(), AnchorText: anchorText}
}

type AttributeInfo struct {
	Rel      *string `json:"rel"`
	HrefLang *string `json:"hreflang"`
	Title    *string `json:"title"`
	Type     *string `json:"type"`
	Alt      *string `json:"alt"`
	Sizes    *string `json:"sizes"`
}

func ParseRawURL(rawURL string) (output *url.URL, err error) {
	rawURL = strings.Split(rawURL, "#")[0]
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
