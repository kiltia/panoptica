package contparser

type UrlType string

const (
	BASE   UrlType = "Base"
	PARSED UrlType = "Parsed"
)

type UrlParseError struct {
	Url     string  `json:"url"`
	UrlType UrlType `json:"url_type"`
	Reason  string  `json:"reason"`
}

func NewUrlParseError(
	wrappedError error,
	url string,
	urlType UrlType,
) *UrlParseError {
	return &UrlParseError{
		Url:     url,
		UrlType: urlType,
		Reason:  wrappedError.Error(),
	}
}

func (UrlParseError UrlParseError) Error() string {
	return UrlParseError.Reason
}
