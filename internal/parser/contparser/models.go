package contparser

// The actual data that was parsed from the page.
type ParsedData struct {
	Title              *string            `json:"title"`
	Header             *string            `json:"header"`
	Footer             *string            `json:"footer"`
	PageHtml           string             `json:"page_html"`
	Description        *string            `json:"description"`
	Keywords           []string           `json:"keywords"`
	FullText           *string            `json:"full_text"`
	FacebookProperties FacebookProperties `json:"facebook_properties"`
	TwitterProperties  TwitterProperties  `json:"twitter_properties"`
	Urls               []CrawledUrl       `json:"urls"`
	Emails             []string           `json:"emails"`   // NOTE(evgenymng): what's that for?
	Warnings           []UrlParseError    `json:"warnings"` // NOTE(evgenymng): what's that for?
}

type CrawledUrl struct {
	Original   string        `json:"original"`
	URL        string        `json:"url"`
	Type       string        `json:"type"`
	TagName    string        `json:"tag_name"`
	AnchorText *string       `json:"anchor_text"`
	Attributes AttributeInfo `json:"attributes"`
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
