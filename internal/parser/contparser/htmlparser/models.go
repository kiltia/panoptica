package htmlparser

// The data that was parsed from the page.
type HtmlData struct {
	Title              *string            `json:"title"`
	Header             string             `json:"header"`
	Footer             string             `json:"footer"`
	PageHtml           string             `json:"page_html"`
	Description        *string            `json:"description"`
	Keywords           *string            `json:"keywords"`
	FullText           string             `json:"full_text"`
	FacebookProperties FacebookProperties `json:"facebook_properties"`
	TwitterProperties  TwitterProperties  `json:"twitter_properties"`
	Urls               []CrawledUrl       `json:"urls"`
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

func (cu *CrawledUrl) AsDiscovererInput() (string, string) {
	anchorText := ""
	if cu.AnchorText != nil {
		anchorText = *cu.AnchorText
	}
	return anchorText, cu.PathText
}
