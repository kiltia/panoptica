package contparser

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
		"url parse error, url: %q, url type: %s, reason: %s",
		err.Url, err.UrlType, err.Reason,
	)
}
