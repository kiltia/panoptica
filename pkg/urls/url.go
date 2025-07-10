package urls

import "net/url"

type ShortUrlInfo struct {
	URL        string `json:"url"`
	AnchorText string `json:"anchor_text"`
}

type ScrapedURL struct {
	Original   string        `json:"original"`
	URL        string        `json:"url"`
	Type       string        `json:"type"`
	TagName    string        `json:"tag_name"`
	AnchorText *string       `json:"anchor_text"`
	Attributes AttributeInfo `json:"attributes"`
	PathText   string        `json:"-"`
}

func (cu ScrapedURL) FinalURL() string {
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

func (cu ScrapedURL) AsShortURLInput() ShortUrlInfo {
	anchorText := ""
	if cu.AnchorText != nil {
		anchorText = *cu.AnchorText
	}
	return ShortUrlInfo{URL: cu.FinalURL(), AnchorText: anchorText}
}

func (cu ScrapedURL) AsURL() url.URL {
	parsedURL, _ := url.Parse(cu.FinalURL())
	return *parsedURL
}

type AttributeInfo struct {
	Rel      *string `json:"rel"`
	HrefLang *string `json:"hreflang"`
	Title    *string `json:"title"`
	Type     *string `json:"type"`
	Alt      *string `json:"alt"`
	Sizes    *string `json:"sizes"`
}
