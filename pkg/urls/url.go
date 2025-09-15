package urls

import (
	"errors"
	"net/url"
	"strings"

	"crawler/pkg/urls/urlparse"
)

type ShortURLInfo struct {
	URL        string `json:"url"`
	AnchorText string `json:"anchor_text"`
}

type RawURL = string

type ScrapedURL struct {
	Original    string        `json:"original"`
	ResolvedURL string        `json:"url"`
	Type        string        `json:"type"`
	TagName     string        `json:"tag_name"`
	AnchorText  *string       `json:"anchor_text"`
	Attributes  AttributeInfo `json:"attributes"`
	PathText    string        `json:"-"`
}

func (cu ScrapedURL) AsDiscovererInput() (string, string, error) {
	anchorText := ""
	if cu.AnchorText != nil {
		anchorText = *cu.AnchorText
	}
	pathText, err := getPathText(cu.ResolvedURL)
	if err != nil {
		return "", "", err
	}
	return anchorText, pathText, nil
}

func (cu ScrapedURL) AsShortURLInput() ShortURLInfo {
	anchorText := ""
	if cu.AnchorText != nil {
		anchorText = *cu.AnchorText
	}
	return ShortURLInfo{URL: cu.ResolvedURL, AnchorText: anchorText}
}

type AttributeInfo struct {
	Rel      *string `json:"rel"`
	HrefLang *string `json:"hreflang"`
	Title    *string `json:"title"`
	Type     *string `json:"type"`
	Alt      *string `json:"alt"`
	Sizes    *string `json:"sizes"`
}

func ParseRawURL(rawURL string) (*url.URL, error) {
	url, err := urlparse.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	switch url.Scheme {
	case "http", "https":
		return url, nil
	case "":
		return url, nil
	default:
		return nil, errors.New("unexpected input scheme")
	}
}

func Normalize(url *url.URL) *url.URL {
	newURL := *url
	if newURL.Path == "" {
		newURL.Path = "/"
	}
	return &newURL
}

// GetURLOptions tries different variants of an [u]:
// different schemas, w/ and w/o "www" prefix.
func GetURLOptions(u *url.URL) (
	urlsToTry []url.URL,
	err error,
) {
	host := u.Host

	var schemes []string
	if u.Scheme == "" {
		schemes = []string{"https", "http"}
	} else {
		schemes = []string{u.Scheme}
	}

	var hostPrefixes []string
	if after, trimmed := strings.CutPrefix(host, "www."); trimmed {
		host = after
		hostPrefixes = []string{"www."}
	} else {
		hostPrefixes = []string{"", "www."}
	}

	var urlOptions []url.URL
	for _, scheme := range schemes {
		for _, hostPrefix := range hostPrefixes {
			u.Scheme = scheme
			u.Host = hostPrefix + host
			urlOptions = append(urlOptions, *u)
		}
	}

	return urlOptions, nil
}
