package contparser

import (
	"bytes"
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

func New() *HtmlParser {
	ps := []string{"href", "aHref", "action", "src", "realsrc"}
	return &HtmlParser{
		UrlPatterns: ps,
	}
}

func (htmlParser *HtmlParser) GetElementsByTagName(
	doc *html.Node,
	tagName string,
) (elems []*html.Node) {
	var finder func(*html.Node)
	finder = func(node *html.Node) {
		if node.Type == html.ElementNode &&
			(tagName == "*" || node.Data == tagName) {
			elems = append(elems, node)
		}

		for child := node.FirstChild; child != nil; child = child.NextSibling {
			finder(child)
		}
	}

	for child := doc.FirstChild; child != nil; child = child.NextSibling {
		finder(child)
	}
	if len(elems) == 0 {
		return nil
	}
	return elems
}

func (htmlParser *HtmlParser) GetTextTitles(doc *html.Node) (titles []string) {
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

func (cparser *HtmlParser) GetFullTexts(doc *html.Node) (texts []string) {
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

func (cparser *HtmlParser) GetHeaders(doc *html.Node) (headers []string) {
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

	headerElements := cparser.GetElementsByTagName(doc, "header")

	for _, headerElement := range headerElements {
		headerFullTexts := cparser.GetFullTexts(headerElement)
		if len(headerFullTexts) != 0 {
			headers = append(headers, headerFullTexts...)
		}
	}

	traverse(doc)
	return headers
}

func (cparser *HtmlParser) GetFooters(doc *html.Node) (footers []string) {
	footerElements := cparser.GetElementsByTagName(doc, "footer")

	for _, footerElement := range footerElements {
		footerFullTexts := cparser.GetFullTexts(footerElement)
		if len(footerFullTexts) != 0 {
			footers = append(footers, footerFullTexts...)
		}
	}
	return footers
}

func (cparser *HtmlParser) GetMeta(
	doc *html.Node,
	metaProperty string,
	value string,
) (contents []string) {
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

func (hp *HtmlParser) GetUrls(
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
			for _, pattern := range hp.UrlPatterns {
				originalUrl, isUrl := attrsMap[pattern]
				if isUrl {
					finalUrl, err := joinUrl(
						baseUrl,
						strings.TrimSpace(originalUrl),
					)
					if err != nil {
						errors = append(errors, *err)
						return
					}
					var anchorText *string
					if n.FirstChild != nil {
						anchorText = &n.FirstChild.Data
					}
					// NOTE(sokunkov): Bad, currently only used for
					// backwards compatibility
					if anchorText == nil && pattern == "href" {
						defaultAnchorText := ""
						anchorText = &defaultAnchorText
					}
					url := CrawledUrl{
						Original:   originalUrl,
						URL:        finalUrl,
						Type:       pattern,
						TagName:    n.Data,
						AnchorText: anchorText,
						PathText:   getPathText(finalUrl),
						Attributes: AttributeInfo{
							Rel:      util.GetOrNil(attrsMap, "rel"),
							HrefLang: util.GetOrNil(attrsMap, "hreflang"),
							Title:    util.GetOrNil(attrsMap, "title"),
							Type:     util.GetOrNil(attrsMap, "type"),
							Alt:      util.GetOrNil(attrsMap, "alt"),
							Sizes:    util.GetOrNil(attrsMap, "sizes"),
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

func (cparser *HtmlParser) GetEmails(node *html.Node) []string {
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

func (cparser *HtmlParser) NodeToHTML(n *html.Node) (string, error) {
	var buf bytes.Buffer
	err := html.Render(&buf, n)
	if err != nil {
		return "", nil
	}
	return buf.String(), nil
}

func (hp *HtmlParser) ParseBody(
	body io.ReadCloser,
	baseUrl string,
) (ParsedData, error) {
	doc, err := html.Parse(body)
	if err != nil {
		return ParsedData{}, err
	}

	parsedUrls, warnings := hp.GetUrls(doc, baseUrl)
	rawHtml, err := hp.NodeToHTML(doc)
	if err != nil {
		return ParsedData{}, err
	}
	return ParsedData{
		Title: joinTexts(hp.GetTextTitles(doc), "\n"),
		Description: joinTexts(
			hp.GetMeta(doc, "name", "description"),
			"\n",
		),
		Urls:     parsedUrls,
		FullText: strings.Join(hp.GetFullTexts(doc), "\n"),
		Header:   strings.Join(hp.GetHeaders(doc), "\n"),
		Footer:   strings.Join(hp.GetFooters(doc), "\n"),
		Keywords: joinTexts(hp.GetMeta(doc, "name", "keywords"), " "),
		FacebookProperties: FacebookProperties{
			Title: joinTexts(
				hp.GetMeta(doc, "property", "og:title"),
				"\n",
			),
			Description: joinTexts(
				hp.GetMeta(doc, "property", "og:description"),
				"\n",
			),
		},
		TwitterProperties: TwitterProperties{
			Title: joinTexts(
				hp.GetMeta(doc, "property", "twitter:description"),
				"\n",
			),
			Description: joinTexts(
				hp.GetMeta(doc, "property", "twitter:title"),
				"\n",
			),
		},
		Warnings: warnings,
		Emails:   hp.GetEmails(doc),
		PageHtml: rawHtml,
	}, nil
}
