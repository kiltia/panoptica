package htmlparser

import (
	"net/url"
	"strings"

	"crawler/internal/scraper/util"
	"crawler/pkg/parse"
)

// The data that was parsed from the page.
type HtmlData struct {
	Title              *string            `json:"title"`
	Header             string             `json:"header"`
	Footer             string             `json:"footer"`
	PageHtml           string             `json:"page_html"`
	PageMarkdown       string             `json:"page_markdown"`
	Description        *string            `json:"description"`
	Keywords           *string            `json:"keywords"`
	FullText           string             `json:"full_text"`
	SocialLinks        SocialLinks        `json:"social_links"`
	FacebookProperties FacebookProperties `json:"facebook_properties"`
	TwitterProperties  TwitterProperties  `json:"twitter_properties"`
	Urls               []parse.CrawledUrl `json:"urls"`
	Emails             []string           `json:"emails"`
	Warnings           []UrlParseError    `json:"warnings"`
}

type AttributeInfo struct {
	Rel      *string `json:"rel"`
	HrefLang *string `json:"hreflang"`
	Title    *string `json:"title"`
	Type     *string `json:"type"`
	Alt      *string `json:"alt"`
	Sizes    *string `json:"sizes"`
}

type FacebookProperties struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

type TwitterProperties struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

type CrawledUrl struct {
	Original   string        `json:"original"`
	URL        string        `json:"url"`
	Type       string        `json:"type"`
	TagName    string        `json:"tag_name"`
	AnchorText *string       `json:"anchor_text"`
	Attributes AttributeInfo `json:"attributes"`
	PathText   string        `json:"-"`
}

type SocialLinks struct {
	Instagram []string `json:"instagram"`
	LinkedIn  []string `json:"linkedin"`
	Facebook  []string `json:"facebook"`
	YouTube   []string `json:"youtube"`
	Twitter   []string `json:"twitter"`
	Pinterest []string `json:"pinterest"`
	TikTok    []string `json:"tiktok"`
}

func (cu *CrawledUrl) AsDiscovererInput() (string, string) {
	anchorText := ""
	if cu.AnchorText != nil {
		anchorText = *cu.AnchorText
	}
	return anchorText, cu.PathText
}

func (cu *CrawledUrl) isSubdomainOfDomain(hostUrl string) bool {
	hostURL, _ := url.Parse(hostUrl)
	finalURL, _ := url.Parse(cu.URL)
	partsTarget := strings.Split(finalURL.Hostname(), ".")
	partsDomain := strings.Split(hostURL.Hostname(), ".")
	if len(partsDomain) > len(partsTarget) {
		return false
	}
	for i := 0; i < len(partsDomain); i++ {
		if partsDomain[len(partsDomain)-1-i] != partsTarget[len(partsTarget)-1-i] {
			return false
		}
	}
	return true
}

func (cu *CrawledUrl) IsUseful(hostUrl string) bool {
	finalURL, _ := url.Parse(cu.URL)
	return finalURL.Hostname() != "" && cu.isSubdomainOfDomain(hostUrl) &&
		cu.Type == "href" &&
		!util.Contains(ignoredExtensions, cu.URL)
}
