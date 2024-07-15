package htmlparser

import "fmt"

type UrlType string

const (
	UrlTypeBase   UrlType = "Base"
	UrlTypeParsed UrlType = "Parsed"
)

type UrlParseError struct {
	Url     string  `json:"url"`
	UrlType UrlType `json:"url_type"`
	Reason  string  `json:"reason"`
}

func (err UrlParseError) Error() string {
	return fmt.Sprintf(
		"URL parse error, url: %q, url type: %s, reason: %s",
		err.Url, err.UrlType, err.Reason,
	)
}
