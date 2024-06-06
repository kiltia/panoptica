package contparser

import (
	"io"
	"regexp"
	"strings"

	"crawler/internal/util"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type HtmlParser struct {
	UrlPatterns []string
}

func NewHtmlParser() *HtmlParser {
	var UrlPatterns []string = []string{"href", "aHref", "action", "src", "realsrc"}
	return &HtmlParser{
		UrlPatterns: UrlPatterns,
	}
}

func (htmlParser *HtmlParser) GetElementsByTagName(
	doc *html.Node,
	tagName string,
) []*html.Node {
	var results []*html.Node
	var finder func(*html.Node)

	finder = func(node *html.Node) {
		if node.Type == html.ElementNode &&
			(tagName == "*" || node.Data == tagName) {
			results = append(results, node)
		}

		for child := node.FirstChild; child != nil; child = child.NextSibling {
			finder(child)
		}
	}

	for child := doc.FirstChild; child != nil; child = child.NextSibling {
		finder(child)
	}
	if len(results) == 0 {
		return nil
	}
	return results
}

func (htmlParser *HtmlParser) GetTextTitles(doc *html.Node) []string {
	var titles []string
	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode && n.DataAtom == atom.Title {
			if n.FirstChild != nil && n.FirstChild.Type == html.TextNode {
				titles = append(titles, strings.TrimSpace(n.FirstChild.Data))
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(doc)
	return titles
}

func (htmlParser *HtmlParser) GetFullTexts(doc *html.Node) []string {
	var texts []string
	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.TextNode && n.Parent != nil &&
			n.Parent.DataAtom != atom.Script && n.Parent.DataAtom != atom.Style {
			text := strings.TrimSpace(n.Data)
			if text != "" {
				texts = append(texts, text)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(doc)
	return texts
}

func (htmlParser *HtmlParser) GetHeaders(doc *html.Node) []string {
	var headers []string
	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "h1", "h2", "h3", "h4", "h5", "h6":
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					if c.Type == html.TextNode {
						headers = append(headers, strings.TrimSpace(c.Data))
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(doc)
	return headers
}

func (htmlParser *HtmlParser) GetFooters(doc *html.Node) []string {
	var footers []string
	footerElements := htmlParser.GetElementsByTagName(doc, "footer")

	for _, footerElement := range footerElements {
		footerFullTexts := htmlParser.GetFullTexts(footerElement)
		if len(footerFullTexts) != 0 {
			footers = append(footers, footerFullTexts...)
		}
	}

	return footers
}

func (htmlParser *HtmlParser) GetMeta(
	doc *html.Node,
	metaProperty, value string,
) []string {
	var contents []string
	metaProperty = strings.ToLower(metaProperty)
	value = strings.ToLower(value)

	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode && n.DataAtom == atom.Meta {
			for _, a := range n.Attr {
				if strings.ToLower(a.Key) == metaProperty &&
					strings.ToLower(a.Val) == value {
					for _, attr := range n.Attr {
						if attr.Key == "content" {
							contents = append(contents, attr.Val)
							break
						}
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(doc)
	return contents
}

func (htmlParser *HtmlParser) GetUrls(
	doc *html.Node,
	baseUrl string,
) ([]CrawledUrl, []UrlParseError) {
	urls := make([]CrawledUrl, 0)
	errors := make([]UrlParseError, 0)
	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode {
			attrsMap := make(map[string]string)
			for _, a := range n.Attr {
				attrsMap[a.Key] = a.Val
			}
			for _, pattern := range htmlParser.UrlPatterns {
				originalUrl, isUrl := attrsMap[pattern]
				if isUrl {
					finalUrl, err := joinUrl(baseUrl, originalUrl)
					if err != nil {
						errors = append(errors, *err)
						return
					}
					url := CrawledUrl{
						Original: originalUrl,
						URL:      *finalUrl,
						Type:     pattern,
						TagName:  n.Data,
						AnchorText: util.GetOrEmpty(
							attrsMap,
							"data-analytics-title",
						),
						Attributes: AttributeInfo{
							Rel:      util.GetOrEmpty(attrsMap, "rel"),
							HrefLang: util.GetOrEmpty(attrsMap, "hreflang"),
							Title:    util.GetOrEmpty(attrsMap, "title"),
							Type:     util.GetOrEmpty(attrsMap, "type"),
							Alt:      util.GetOrEmpty(attrsMap, "alt"),
							Sizes:    util.GetOrEmpty(attrsMap, "sizes"),
						},
					}
					urls = append(urls, url)
					break
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(doc)
	return urls, errors
}

func (htmlParser *HtmlParser) GetEmails(node *html.Node) []string {
	emailRegex := regexp.MustCompile(
		`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`,
	)
	emailsSet := make(map[string]bool, 0)

	var traverse func(n *html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode {
			for _, a := range n.Attr {
				if a.Key == "href" && strings.HasPrefix(a.Val, "mailto:") {
					emailsSet[strings.TrimPrefix(a.Val, "mailto:")] = true
				} else {
					matches := emailRegex.FindAllString(a.Val, -1)
					for _, email := range matches {
						emailsSet[strings.TrimPrefix(email, "mailto:")] = true
					}
				}
			}
		}
		if n.Type == html.TextNode {
			matches := emailRegex.FindAllString(n.Data, -1)
			for _, email := range matches {
				emailsSet[strings.TrimPrefix(email, "mailto:")] = true
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(node)
	return util.Keys(emailsSet)
}

func (htmlParser *HtmlParser) ParseBody(
	body io.ReadCloser,
	baseUrl string,
) (*ParsedData, error) {
	doc, err := html.Parse(body)
	if err != nil {
		return nil, err
	}
	parsedURLs, warnings := htmlParser.GetUrls(doc, baseUrl)
	return &ParsedData{
		Title: joinTexts(htmlParser.GetTextTitles(doc), "\n"),
		Description: joinTexts(
			htmlParser.GetMeta(doc, "name", "description"),
			"\n",
		),
		Urls:     parsedURLs,
		FullText: joinTexts(htmlParser.GetFullTexts(doc), "\n"),
		Header:   joinTexts(htmlParser.GetHeaders(doc), " "),
		Footer:   joinTexts(htmlParser.GetFooters(doc), "\n"),
		Keywords: htmlParser.GetMeta(doc, "name", "keywords"),
		FacebookProperties: FacebookProperties{
			Title: joinTexts(
				htmlParser.GetMeta(doc, "property", "og:title"),
				"\n",
			),
			Description: joinTexts(
				htmlParser.GetMeta(doc, "property", "og:description"),
				"\n",
			),
		},
		TwitterProperties: TwitterProperties{
			Title: joinTexts(
				htmlParser.GetMeta(doc, "property", "twitter:description"),
				"\n",
			),
			Description: joinTexts(
				htmlParser.GetMeta(doc, "property", "twitter:title"),
				"\n",
			),
		},
		Warnings: warnings,
		Emails:   htmlParser.GetEmails(doc),
	}, nil
}
